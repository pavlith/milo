package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	data "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
)

// The Pages transaction owns document links, templates and the local query
// projection. Queue keys change in that same transaction, including during
// duplication, migration, property deletion and template instantiation.
const dataBridgeSchema = `
CREATE TABLE data_bindings(
 collection_id TEXT PRIMARY KEY REFERENCES collections(id),
 title_id TEXT NOT NULL UNIQUE,
 schema_revision INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE data_pending(
 seq INTEGER PRIMARY KEY AUTOINCREMENT,
 collection_id TEXT NOT NULL REFERENCES collections(id),
 record_id TEXT NOT NULL,
 UNIQUE(collection_id,record_id)
);
INSERT INTO data_bindings(collection_id,title_id) SELECT id,lower(hex(randomblob(16))) FROM collections WHERE deleted=0;
INSERT INTO data_pending(collection_id,record_id) SELECT collection_id,'' FROM data_bindings;
INSERT INTO data_pending(collection_id,record_id) SELECT r.collection_id,r.id FROM collection_records r JOIN data_bindings b ON b.collection_id=r.collection_id WHERE r.deleted=0;
` + dataQueueTriggers

const updateDataQueueTriggers = `
DROP TRIGGER data_collection_add;
DROP TRIGGER data_collection_change;
DROP TRIGGER data_property_add;
DROP TRIGGER data_property_change;
DROP TRIGGER data_record_add;
DROP TRIGGER data_record_change;
DROP TRIGGER data_cell_add;
DROP TRIGGER data_cell_change;
DROP TRIGGER data_cell_remove;
` + dataQueueTriggers

// An outer UPSERT can override INSERT OR REPLACE in a trigger. Explicit
// conflict targets also ensure that an earlier publish cannot clear a new edit.
const dataQueueTriggers = `
CREATE TRIGGER data_collection_add AFTER INSERT ON collections BEGIN
 INSERT INTO data_bindings(collection_id,title_id) VALUES(new.id,lower(hex(randomblob(16))));
 INSERT INTO data_pending(collection_id,record_id) VALUES(new.id,'')
 ON CONFLICT(collection_id,record_id) DO UPDATE SET seq=excluded.seq;
END;
CREATE TRIGGER data_collection_change AFTER UPDATE OF title,deleted ON collections BEGIN
 INSERT INTO data_pending(collection_id,record_id) VALUES(new.id,'')
 ON CONFLICT(collection_id,record_id) DO UPDATE SET seq=excluded.seq;
END;
CREATE TRIGGER data_property_add AFTER INSERT ON collection_properties BEGIN
 INSERT INTO data_pending(collection_id,record_id) VALUES(new.collection_id,'')
 ON CONFLICT(collection_id,record_id) DO UPDATE SET seq=excluded.seq;
END;
CREATE TRIGGER data_property_change AFTER UPDATE ON collection_properties BEGIN
 INSERT INTO data_pending(collection_id,record_id) VALUES(new.collection_id,'')
 ON CONFLICT(collection_id,record_id) DO UPDATE SET seq=excluded.seq;
END;
CREATE TRIGGER data_record_add AFTER INSERT ON collection_records BEGIN
 INSERT INTO data_pending(collection_id,record_id) VALUES(new.collection_id,new.id)
 ON CONFLICT(collection_id,record_id) DO UPDATE SET seq=excluded.seq;
END;
CREATE TRIGGER data_record_change AFTER UPDATE ON collection_records BEGIN
 INSERT INTO data_pending(collection_id,record_id) VALUES(new.collection_id,new.id)
 ON CONFLICT(collection_id,record_id) DO UPDATE SET seq=excluded.seq;
END;
CREATE TRIGGER data_cell_add AFTER INSERT ON collection_cells BEGIN
 INSERT INTO data_pending(collection_id,record_id) VALUES(new.collection_id,new.record_id)
 ON CONFLICT(collection_id,record_id) DO UPDATE SET seq=excluded.seq;
END;
CREATE TRIGGER data_cell_change AFTER UPDATE ON collection_cells BEGIN
 INSERT INTO data_pending(collection_id,record_id) VALUES(new.collection_id,new.record_id)
 ON CONFLICT(collection_id,record_id) DO UPDATE SET seq=excluded.seq;
END;
CREATE TRIGGER data_cell_remove AFTER DELETE ON collection_cells BEGIN
 INSERT INTO data_pending(collection_id,record_id) VALUES(old.collection_id,old.record_id)
 ON CONFLICT(collection_id,record_id) DO UPDATE SET seq=excluded.seq;
END;
`

type dataBridge struct {
	client *data.Client
	cancel context.CancelFunc
	done   chan struct{}
	wake   chan struct{}
	mu     sync.Mutex
}

func (s *Store) connectData(client *data.Client) {
	ctx, cancel := context.WithCancel(context.Background())
	b := &dataBridge{client: client, cancel: cancel, done: make(chan struct{}), wake: make(chan struct{}, 1)}
	s.bridge = b
	go func() {
		defer close(b.done)
		for {
			if ctx.Err() != nil {
				return
			}
			found, err := s.publishNext(ctx)
			if err == nil && found {
				continue
			}
			delay := time.Minute
			if err != nil {
				delay = 5 * time.Second
			}
			select {
			case <-b.wake:
			case <-time.After(delay):
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (s *Store) publishNext(ctx context.Context) (bool, error) {
	b := s.bridge
	b.mu.Lock()
	defer b.mu.Unlock()
	var seq int64
	var cid, rid, titleID string
	err := s.QueryRowContext(ctx, `SELECT p.seq,p.collection_id,p.record_id,b.title_id FROM data_pending p
 JOIN data_bindings b ON b.collection_id=p.collection_id ORDER BY p.seq LIMIT 1`).Scan(&seq, &cid, &rid, &titleID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	revision, err := s.publish(ctx, cid, rid, titleID)
	if err != nil {
		// Rotate a failing item so unrelated collections can still migrate.
		_, _ = s.ExecContext(ctx, "INSERT OR REPLACE INTO data_pending(collection_id,record_id) SELECT collection_id,record_id FROM data_pending WHERE seq=?", seq)
		return true, err
	}
	err = local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE data_bindings SET schema_revision=? WHERE collection_id=?", revision, cid); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM data_pending WHERE seq=?", seq)
		return err
	})
	return true, err
}

func dataFields(c *Collection, titleID string) []data.Field {
	title := "Title"
	for slices.ContainsFunc(c.Properties, func(p CollectionProperty) bool { return strings.EqualFold(p.Name, title) }) {
		title = "_" + title
	}
	fields := []data.Field{{ID: titleID, Name: title, Kind: data.FieldText}}
	for _, p := range c.Properties {
		fields = append(fields, data.Field{ID: p.ID, Name: p.Name, Kind: data.FieldKind(p.Kind)})
	}
	return fields
}

func (s *Store) publish(ctx context.Context, cid, rid, titleID string) (int64, error) {
	client := s.bridge.client
	c, err := s.Collection(ctx, cid)
	if err != nil {
		return 0, err
	}
	key := data.CollectionRequest{CollectionID: cid}
	schema, err := client.GetSchema(ctx, key)
	if err != nil {
		if c == nil {
			var rev int64
			if e := s.QueryRowContext(ctx, "SELECT schema_revision FROM data_bindings WHERE collection_id=?", cid).Scan(&rev); e == nil && rev == 0 {
				return 0, nil
			}
			return 0, err
		}
		// Create and bind atomically. An existing unbound collection is never
		// adopted, even if it happens to have the same ID and name.
		fields := dataFields(c, titleID)
		payload, e := json.Marshal(map[string]any{"format": "milo.data.collections/1", "collections": []any{map[string]any{"id": cid, "name": collectionName(c), "fields": fields}}})
		if e != nil {
			return 0, e
		}
		if _, e = client.ImportPackage(ctx, data.PackageImportRequest{Payload: string(payload)}); e != nil {
			return 0, e
		}
		schema, err = client.GetSchema(ctx, key)
		if err != nil {
			return 0, err
		}
	}
	if len(schema.Fields) == 0 || schema.Fields[0].ID != titleID || schema.Collection.Owner != ID {
		return 0, local.Invalid()
	}
	rev := schema.Collection.Revision
	if c == nil {
		if schema.Collection.Archived {
			return rev, nil
		}
		archived, e := client.UpdateCollection(ctx, data.UpdateCollectionRequest{CollectionID: cid, Revision: rev, Name: schema.Collection.Name, Archived: true})
		return archived.Revision, e
	}
	if schema.Collection.Archived {
		return 0, local.Unavailable()
	}
	if name := collectionName(c); name != schema.Collection.Name {
		renamed, e := client.UpdateCollection(ctx, data.UpdateCollectionRequest{CollectionID: cid, Revision: rev, Name: name})
		if e != nil {
			return 0, e
		}
		rev = renamed.Revision
	}
	fields := dataFields(c, titleID)
	if !slices.EqualFunc(fields, schema.Fields, func(a, b data.Field) bool { return a.ID == b.ID && a.Name == b.Name && a.Kind == b.Kind }) {
		req := data.SchemaMigrationRequest{ReplaceSchemaRequest: data.ReplaceSchemaRequest{CollectionID: cid, Revision: rev, Fields: fields}}
		for _, old := range schema.Fields {
			if !slices.ContainsFunc(fields, func(f data.Field) bool { return f.ID == old.ID }) {
				var removed bool
				if err := s.QueryRowContext(ctx, "SELECT deleted FROM collection_properties WHERE collection_id=? AND id=?", cid, old.ID).Scan(&removed); err != nil || !removed {
					return 0, local.Invalid()
				}
				req.DropFields = append(req.DropFields, old.ID)
			}
		}
		receipt, e := client.MigrateSchema(ctx, req)
		if e != nil {
			return 0, e
		}
		if !receipt.Applied {
			return 0, local.Unavailable()
		}
		rev = receipt.Revision
	}
	if rid == "" {
		return rev, nil
	}
	return rev, s.publishRecord(ctx, cid, rid, rev, fields)
}

// Pages allows duplicate collection titles. The stable suffix keeps the
// owner-scoped Data catalog unambiguous without changing document titles.
func collectionName(c *Collection) string {
	return c.Title + " · " + c.ID[:12]
}

func (s *Store) publishRecord(ctx context.Context, cid, rid string, revision int64, fields []data.Field) error {
	client := s.bridge.client
	values := data.RecordValues{}
	var deleted bool
	err := local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		var title string
		if err := tx.QueryRowContext(ctx, "SELECT title,deleted FROM collection_records WHERE collection_id=? AND id=?", cid, rid).Scan(&title, &deleted); err != nil {
			return err
		}
		if deleted {
			return nil
		}
		values[fields[0].ID], _ = json.Marshal(title)
		rows, err := tx.QueryContext(ctx, "SELECT property_id,value FROM collection_cells WHERE collection_id=? AND record_id=?", cid, rid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var key, v string
			if err := rows.Scan(&key, &v); err != nil {
				return err
			}
			values[key] = json.RawMessage(v)
		}
		return rows.Err()
	})
	if err != nil {
		return err
	}
	lookup := data.RecordProjectionRequest{CollectionID: cid, RecordID: rid, Fields: []string{}}
	current, err := client.FindRecord(ctx, lookup)
	if err != nil {
		return err
	}
	op := data.RecordMutation{ID: rid, Kind: data.InsertRecord}
	if current != nil {
		op.Kind = data.PatchRecord
		op.Revision = current.Revision
	}
	write := func() error {
		result, err := client.MutateCollections(ctx, data.MutationRequest{Collections: []data.CollectionMutation{{CollectionID: cid, SchemaRevision: revision, Operations: []data.RecordMutation{op}}}})
		if err != nil {
			return err
		}
		if len(result) != 1 || len(result[0].Results) != 1 || result[0].Results[0].ID != rid {
			return local.Unavailable()
		}
		op.Kind = data.PatchRecord
		op.Revision = result[0].Results[0].Revision
		return nil
	}
	if deleted {
		if current == nil {
			return nil
		}
		op.Kind = data.RemoveRecord
		return write()
	}
	// Keep each request below the plugin IPC limit. A pending generation
	// remains visible until every fragment has been acknowledged.
	op.Values = data.RecordValues{}
	size := 0
	for _, f := range fields {
		raw := values[f.ID]
		if raw == nil {
			raw = json.RawMessage("null")
		}
		encoded, err := json.Marshal(raw)
		if err != nil {
			return err
		}
		if size+len(encoded)+40 > 12<<10 && len(op.Values) > 0 {
			if err := write(); err != nil {
				return err
			}
			op.Values = data.RecordValues{}
			size = 0
		}
		op.Values[f.ID] = raw
		size += len(encoded) + 40
	}
	return write()
}

// A record is served by Data after the matching local generation is
// acknowledged. During migration the existing projection remains readable.
func (s *Store) dataCells(ctx context.Context, tx *sql.Tx, req CellReadRequest) (CellPage, bool, error) {
	var pending bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM data_pending WHERE collection_id=? AND record_id IN ('',?))`, req.ID, req.RecordID).Scan(&pending)
	if err != nil || pending {
		return CellPage{}, false, err
	}
	props, err := readProperties(ctx, tx, req.ID)
	if err != nil {
		return CellPage{}, false, err
	}
	slices.SortFunc(props, func(a, b CollectionProperty) int { return strings.Compare(a.ID, b.ID) })
	page := CellPage{Items: []CellChange{}}
	var revision int64
	for len(props) > 0 {
		group := props[:min(cellPageSize, len(props))]
		props = props[len(group):]
		var ids []string
		for _, p := range group {
			if p.ID > req.After {
				ids = append(ids, p.ID)
			}
		}
		if len(ids) == 0 {
			continue
		}
		row, err := s.bridge.client.FindRecord(ctx, data.RecordProjectionRequest{CollectionID: req.ID, RecordID: req.RecordID, Fields: ids})
		if ctx.Err() != nil {
			return CellPage{}, false, ctx.Err()
		}
		if err != nil || row == nil || row.ID != req.RecordID || revision != 0 && row.Revision != revision {
			return CellPage{}, false, nil
		}
		revision = row.Revision
		for _, p := range group {
			v := row.Values[p.ID]
			if p.ID <= req.After || string(v) == "null" {
				continue
			}
			if len(page.Items) == cellPageSize {
				page.Next = page.Items[len(page.Items)-1].PropertyID
				return page, true, nil
			}
			raw, err := NormalizeCellValue(p.Kind, v)
			if err != nil {
				return CellPage{}, false, err
			}
			page.Items = append(page.Items, CellChange{PropertyID: p.ID, Value: raw})
		}
	}
	return page, true, nil
}
