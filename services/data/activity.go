package data

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"sort"
	"time"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
)

type ChangeEvent = dataapi.ChangeEvent

type ChangePage = dataapi.ChangePage

type ChangeQuery = dataapi.ChangeQuery

func changeTransactionID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// appendChange stores only metadata, never record contents or credentials.
// The event is committed or rolled back together with the domain mutation.
func appendChange(ctx context.Context, tx *sql.Tx, owner, transactionID, cid, rid, kind string, revision int64, fields []string) error {
	raw, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO data_changes(owner,transaction_id,collection_id,record_id,kind,revision,at,fields,actor) VALUES(?,?,?,?,?,?,?,?,?)", owner, transactionID, cid, rid, kind, revision, time.Now().UnixMilli(), string(raw), owner)
	if err != nil {
		return err
	}
	if cid != "" {
		if rid != "" {
			return queueDataResource(ctx, tx, owner, "record", cid+":"+rid)
		}
		return queueCollectionResources(ctx, tx, owner, cid)
	}
	return nil
}

func catalogChange(ctx context.Context, tx *sql.Tx, owner, cid, kind string, revision int64) error {
	id, err := changeTransactionID()
	if err != nil {
		return err
	}
	return appendChange(ctx, tx, owner, id, cid, "", kind, revision, nil)
}

func mutationChange(ctx context.Context, tx *sql.Tx, owner, transactionID, cid string, op RecordMutation, result RecordMutationResult) error {
	ids := make([]string, 0, len(op.Values))
	for id := range op.Values {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	revision := op.Revision
	if result.Record != nil {
		revision = result.Record.Revision
	}
	return appendChange(ctx, tx, owner, transactionID, cid, op.ID, "record."+string(op.Kind), revision, ids)
}

// ListChanges is a durable owner-scoped pull feed. It is not a public event
// bus; consumers must keep their last processed sequence and deduplicate.
func (s *Service) ListChanges(ctx context.Context, owner string, q ChangeQuery) (ChangePage, error) {
	if !validOwner(owner) || q.After < 0 || q.Limit < 1 || q.Limit > MaxPageSize ||
		(q.CollectionID != "" && !local.ValidID(q.CollectionID)) ||
		(q.RecordID != "" && (q.CollectionID == "" || !local.ValidID(q.RecordID))) {
		return ChangePage{}, ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return ChangePage{}, ErrUnavailable
	}
	var floor int64
	if err := s.db.QueryRowContext(ctx, "SELECT COALESCE((SELECT pruned_through FROM data_retention WHERE owner=?),0)", owner).Scan(&floor); err != nil {
		return ChangePage{}, err
	}
	requested := q.After
	q.After = max(q.After, floor)
	where := "owner=? AND sequence>?"
	args := []any{owner, q.After}
	if q.CollectionID != "" {
		where += " AND collection_id=?"
		args = append(args, q.CollectionID)
	}
	if q.RecordID != "" {
		where += " AND record_id=?"
		args = append(args, q.RecordID)
	}
	args = append(args, q.Limit+1)
	rows, err := s.db.QueryContext(ctx, "SELECT sequence,transaction_id,collection_id,record_id,kind,revision,at,fields,actor FROM data_changes WHERE "+where+" ORDER BY sequence LIMIT ?", args...)
	if err != nil {
		return ChangePage{}, err
	}
	defer rows.Close()
	out := ChangePage{Items: make([]ChangeEvent, 0, q.Limit), Next: q.After, PrunedThrough: floor, ResetRequired: requested < floor}
	for rows.Next() {
		if len(out.Items) == q.Limit {
			out.More = true
			break
		}
		var e ChangeEvent
		var raw string
		if err := rows.Scan(&e.Sequence, &e.TransactionID, &e.CollectionID, &e.RecordID, &e.Kind, &e.Revision, &e.At, &raw, &e.Actor); err != nil {
			return ChangePage{}, err
		}
		if err := json.Unmarshal([]byte(raw), &e.Fields); err != nil {
			return ChangePage{}, err
		}
		out.Items = append(out.Items, e)
		out.Next = e.Sequence
	}
	if err := rows.Err(); err != nil {
		return ChangePage{}, err
	}
	return out, nil
}
