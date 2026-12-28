package data

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// One explicit, mutually trusted pair per profile. Only the public pairing
// metadata is durable. The host supplies a fresh shared key out of band.
const syncMigration = `
CREATE TABLE data_sync_peers (
 slot INTEGER PRIMARY KEY CHECK(slot=1), pair TEXT NOT NULL, device TEXT NOT NULL,
 peer TEXT NOT NULL, key_hash BLOB NOT NULL, collection TEXT NOT NULL, received INTEGER NOT NULL DEFAULT 0,
 acknowledged INTEGER NOT NULL DEFAULT 0, sent INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE data_sync_journal (
 sequence INTEGER PRIMARY KEY, transaction_id TEXT UNIQUE NOT NULL, payload BLOB NOT NULL
);
CREATE TABLE data_sync_conflicts (
 sequence INTEGER PRIMARY KEY, payload BLOB NOT NULL
);`

var ErrSyncConflict = errors.New("concurrent record changes require resolution")

const maxSyncBytes = 8 << 20

type SyncPair struct {
	Pair, Device, Peer uuid.UUID
	Collection         string
	Key                [32]byte
}

func (p SyncPair) valid() bool {
	return local.ValidID(p.Collection) && p.Pair != uuid.Nil && p.Device != uuid.Nil && p.Peer != uuid.Nil && p.Peer != p.Device && p.Key != [32]byte{}
}

func (p SyncPair) fingerprint() []byte {
	hash := sha256.Sum256(p.Key[:])
	return hash[:]
}

func (s *Service) PairRecords(ctx context.Context, p SyncPair) error {
	if !p.valid() {
		return ErrInvalid
	}
	return s.packageTransaction(ctx, false, func(_ *Service, tx *sql.Tx) error {
		schema, err := schemaInTx(ctx, tx, UserOwner, p.Collection)
		if err != nil {
			return err
		}
		if schema.Collection.Archived {
			return ErrPermission
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO data_sync_peers(slot,pair,device,peer,collection,key_hash) VALUES(1,?,?,?,?,?)", p.Pair, p.Device, p.Peer, p.Collection, p.fingerprint())
		return err
	})
}

func (s *Service) RevokeRecords(ctx context.Context) error {
	return s.packageTransaction(ctx, false, func(_ *Service, tx *sql.Tx) error {
		for _, q := range []string{"DELETE FROM data_sync_peers", "DELETE FROM data_sync_journal", "DELETE FROM data_sync_conflicts"} {
			if _, err := tx.ExecContext(ctx, q); err != nil {
				return err
			}
		}
		return nil
	})
}

type syncOperation struct {
	Ref      protocol.ResourceRef
	Before   [32]byte
	Fields   map[string][32]byte `json:",omitempty"`
	Mutation RecordMutation
}
type syncTransaction struct {
	ID         string
	Schema     [32]byte
	Operations []syncOperation
}

func digest(value any) ([32]byte, error) {
	raw, err := json.Marshal(value)
	return sha256.Sum256(raw), err
}

func (j *syncTransaction) enabled() bool { return j.ID != "" }
func (j *syncTransaction) begin(ctx context.Context, tx *sql.Tx, batch []CollectionMutation, schemas []CollectionSchema, id string) error {
	var cid string
	err := tx.QueryRowContext(ctx, "SELECT collection FROM data_sync_peers WHERE slot=1").Scan(&cid)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	for i, g := range batch {
		if g.CollectionID != cid {
			continue
		}
		// Reject partial replication of a cross-collection transaction.
		if len(batch) != 1 {
			return ErrPermission
		}
		j.ID = id
		j.Schema, err = digest(schemas[i].Fields)
		return err
	}
	return nil
}

func (j *syncTransaction) capture(ctx context.Context, tx *sql.Tx, cid, table string, fields []Field, op RecordMutation) error {
	ref, err := RecordReference(cid, op.ID)
	if err != nil {
		return err
	}
	item := syncOperation{Ref: ref, Mutation: op}
	if op.Kind != InsertRecord {
		r, err := getRecordInTx(ctx, tx, table, fields, op.ID)
		if err != nil {
			return err
		}
		item.Before, err = digest(r.Values)
		if err != nil {
			return err
		}
		if op.Kind == PatchRecord {
			item.Fields = map[string][32]byte{}
			for key := range op.Values {
				value, err := digest(r.Values[key])
				if err != nil {
					return err
				}
				item.Fields[key] = value
			}
		}
	}
	j.Operations = append(j.Operations, item)
	return nil
}

func (j *syncTransaction) commit(ctx context.Context, tx *sql.Tx) error {
	if !j.enabled() {
		return nil
	}
	raw, err := json.Marshal(j)
	if err != nil {
		return err
	}
	if len(raw) > maxSyncBytes-1024 {
		return ErrRecordSize
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO data_sync_journal(sequence,transaction_id,payload)
        SELECT max(acknowledged, COALESCE((SELECT max(sequence) FROM data_sync_journal),0))+1, ?, ?
        FROM data_sync_peers WHERE slot=1`, j.ID, raw)
	return err
}

type syncPacket struct {
	Sequence, Ack int64
	Transaction   *syncTransaction
}

func (p SyncPair) codec(outgoing bool) (cipher.AEAD, []byte, error) {
	if !p.valid() {
		return nil, nil, ErrInvalid
	}
	block, err := aes.NewCipher(p.Key[:])
	if err != nil {
		return nil, nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	from, to := p.Device, p.Peer
	if !outgoing {
		from, to = to, from
	}
	return aead, fmt.Appendf(nil, "milo-records/v1/%s/%s/%s/%s", p.Pair, from, to, p.Collection), err
}

func (p SyncPair) checkpoint(ctx context.Context, tx *sql.Tx) (received, ack, sent int64, err error) {
	err = tx.QueryRowContext(ctx, "SELECT received,acknowledged,sent FROM data_sync_peers WHERE pair=? AND device=? AND peer=? AND collection=? AND key_hash=?", p.Pair, p.Device, p.Peer, p.Collection, p.fingerprint()).Scan(&received, &ack, &sent)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrPermission
	}
	return
}

// ExportRecords returns one authenticated transaction or an acknowledgement.
// Unacknowledged transactions remain available after restart and retry.
func (s *Service) ExportRecords(ctx context.Context, p SyncPair) ([]byte, error) {
	aead, ad, err := p.codec(true)
	if err != nil {
		return nil, err
	}
	var raw []byte
	err = s.packageTransaction(ctx, false, func(_ *Service, tx *sql.Tx) error {
		received, ack, _, err := p.checkpoint(ctx, tx)
		if err != nil {
			return err
		}
		packet := syncPacket{Ack: received}
		var payload []byte
		err = tx.QueryRowContext(ctx, "SELECT sequence,payload FROM data_sync_journal WHERE sequence>? ORDER BY sequence LIMIT 1", ack).Scan(&packet.Sequence, &payload)
		if err == nil {
			if err := protocol.Decode(payload, &packet.Transaction); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE data_sync_peers SET sent=? WHERE slot=1", packet.Sequence); err != nil {
				return err
			}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		raw, err = json.Marshal(packet)
		return err
	})
	if err != nil {
		return nil, err
	}
	return aead.Seal(nil, nil, raw, ad), nil
}

// ImportRecords checks the authenticated direction and scope before decoding.
// A conflicting payload is retained without advancing the incoming checkpoint.
func (s *Service) ImportRecords(ctx context.Context, p SyncPair, wire []byte) error {
	if len(wire) > maxSyncBytes {
		return ErrRecordSize
	}
	aead, ad, err := p.codec(false)
	if err != nil {
		return err
	}
	raw, err := aead.Open(nil, nil, wire, ad)
	if err != nil {
		return ErrPermission
	}
	var packet syncPacket
	if protocol.Decode(raw, &packet) != nil || packet.Sequence < 0 || packet.Ack < 0 || (packet.Sequence == 0) != (packet.Transaction == nil) {
		return ErrInvalid
	}
	conflict := false
	err = s.packageTransaction(ctx, false, func(scoped *Service, tx *sql.Tx) error {
		received, ack, sent, err := p.checkpoint(ctx, tx)
		if err != nil {
			return err
		}
		if packet.Ack > sent || packet.Sequence > received+1 {
			return ErrInvalid
		}
		if packet.Ack > ack {
			if _, err := tx.ExecContext(ctx, "UPDATE data_sync_peers SET acknowledged=? WHERE slot=1", packet.Ack); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "DELETE FROM data_sync_journal WHERE sequence<=?", packet.Ack); err != nil {
				return err
			}
		}
		if packet.Sequence <= received {
			return nil
		}
		var blocked bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_sync_conflicts WHERE sequence=?)", packet.Sequence).Scan(&blocked); err != nil {
			return err
		}
		if blocked {
			conflict = true
			return nil
		}
		group, err := packet.Transaction.mutation(ctx, tx, p.Collection)
		if errors.Is(err, ErrSyncConflict) {
			conflict = true
			_, err = tx.ExecContext(ctx, "INSERT INTO data_sync_conflicts VALUES(?,?) ON CONFLICT DO NOTHING", packet.Sequence, raw)
			return err
		}
		if err != nil {
			return err
		}
		scoped.replaying = true
		if _, err := scoped.MutateCollections(ctx, UserOwner, []CollectionMutation{group}); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "UPDATE data_sync_peers SET received=? WHERE slot=1", packet.Sequence)
		return err
	})
	if err == nil && conflict {
		return ErrSyncConflict
	}
	return err
}

func (j syncTransaction) mutation(ctx context.Context, tx *sql.Tx, cid string) (CollectionMutation, error) {
	group := CollectionMutation{CollectionID: cid}
	schema, err := schemaInTx(ctx, tx, UserOwner, cid)
	if err != nil {
		return group, err
	}
	group.SchemaRevision = schema.Collection.Revision
	hash, err := digest(schema.Fields)
	if err != nil {
		return group, err
	}
	if hash != j.Schema {
		return group, ErrSyncConflict
	}
	table, err := tableName(cid)
	if err != nil {
		return group, err
	}
	if len(j.Operations) > MaxBatchSize {
		return group, ErrInvalid
	}
	for _, item := range j.Operations {
		op := item.Mutation
		ref, err := RecordReference(cid, op.ID)
		if err != nil || ref != item.Ref {
			return group, ErrInvalid
		}
		current, err := getRecordInTx(ctx, tx, table, schema.Fields, op.ID)
		if op.Kind == InsertRecord {
			if err == nil {
				return group, ErrSyncConflict
			}
			if !errors.Is(err, ErrNotFound) {
				return group, err
			}
			var deleted bool
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_record_tombstones WHERE collection_id=? AND record_id=?)", cid, op.ID).Scan(&deleted); err != nil {
				return group, err
			}
			if deleted {
				return group, ErrSyncConflict
			}
		} else {
			if errors.Is(err, ErrNotFound) {
				return group, ErrSyncConflict
			}
			if err != nil {
				return group, err
			}
			base, err := digest(current.Values)
			if err != nil {
				return group, err
			}
			if base != item.Before || current.Revision != op.Revision {
				if op.Kind != PatchRecord || current.Revision <= op.Revision || len(item.Fields) != len(op.Values) {
					return group, ErrSyncConflict
				}
				for key := range op.Values {
					value, err := digest(current.Values[key])
					if err != nil {
						return group, err
					}
					if value != item.Fields[key] {
						return group, ErrSyncConflict
					}
				}
				op.Revision = current.Revision
			}
		}
		group.Operations = append(group.Operations, op)
	}
	return group, validateBatch(group.Operations)
}

// PendingConflict returns the blocked transaction for explicit reconciliation.
// Acknowledgement is intentionally separate from reading or retrying it.
func (s *Service) PendingConflict(ctx context.Context, p SyncPair) (int64, []RecordMutation, error) {
	var seq int64
	var changes []RecordMutation
	err := s.packageTransaction(ctx, false, func(_ *Service, tx *sql.Tx) error {
		received, _, _, err := p.checkpoint(ctx, tx)
		if err != nil {
			return err
		}
		var raw []byte
		err = tx.QueryRowContext(ctx, "SELECT sequence,payload FROM data_sync_conflicts WHERE sequence=?", received+1).Scan(&seq, &raw)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		var packet syncPacket
		if protocol.Decode(raw, &packet) != nil || packet.Transaction == nil {
			return ErrInvalid
		}
		for _, op := range packet.Transaction.Operations {
			changes = append(changes, op.Mutation)
		}
		return nil
	})
	return seq, changes, err
}

// KeepLocal acknowledges just the reviewed transaction. The incoming version
// remains in the conflict log until the pairing is revoked.
func (s *Service) KeepLocal(ctx context.Context, p SyncPair, sequence int64) error {
	return s.packageTransaction(ctx, false, func(_ *Service, tx *sql.Tx) error {
		received, _, _, err := p.checkpoint(ctx, tx)
		if err != nil {
			return err
		}
		if sequence != received+1 {
			return ErrRevision
		}
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_sync_conflicts WHERE sequence=?)", sequence).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
		_, err = tx.ExecContext(ctx, "UPDATE data_sync_peers SET received=? WHERE slot=1", sequence)
		return err
	})
}
