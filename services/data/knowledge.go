package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
	knowledge "github.com/pavlith/milo/services/graph"
)

const resourceIndexMigration = `
CREATE TABLE data_resource_changes(sequence INTEGER PRIMARY KEY AUTOINCREMENT,owner TEXT NOT NULL,kind TEXT NOT NULL,resource_id TEXT NOT NULL,UNIQUE(owner,kind,resource_id));
CREATE INDEX data_resource_changes_owner ON data_resource_changes(owner,sequence);
CREATE TABLE data_resource_epoch(id INTEGER PRIMARY KEY CHECK(id=1),epoch TEXT NOT NULL);
INSERT INTO data_resource_epoch VALUES(1,lower(hex(randomblob(16))));
CREATE TABLE data_resource_seeded(id INTEGER PRIMARY KEY CHECK(id=1));
`

func queueDataResource(ctx context.Context, tx *sql.Tx, owner, kind, id string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO data_resource_changes(owner,kind,resource_id) VALUES(?,?,?) ON CONFLICT(owner,kind,resource_id) DO UPDATE SET sequence=excluded.sequence`, owner, kind, id)
	return err
}
func queueCollectionResources(ctx context.Context, tx *sql.Tx, owner, cid string) error {
	if err := queueDataResource(ctx, tx, owner, "collection", cid); err != nil {
		return err
	}
	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_record_tables WHERE collection_id=?)", cid).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return nil
	}
	table, err := tableName(cid)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO data_resource_changes(owner,kind,resource_id) SELECT ?,'record',?||':'||__id FROM `+table+` WHERE true ON CONFLICT(owner,kind,resource_id) DO UPDATE SET sequence=excluded.sequence`, owner, cid); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO data_resource_changes(owner,kind,resource_id) SELECT ?,'view',?||':'||id FROM data_views WHERE collection_id=? ON CONFLICT(owner,kind,resource_id) DO UPDATE SET sequence=excluded.sequence`, owner, cid, cid)
	return err
}
func seedDataResources(ctx context.Context, db *sql.DB) error {
	return local.Transaction(ctx, db, func(tx *sql.Tx) error {
		var done bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_resource_seeded)").Scan(&done); err != nil {
			return err
		}
		if done {
			return nil
		}
		rows, err := tx.QueryContext(ctx, "SELECT owner,id FROM data_collections ORDER BY id")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var owner, id string
			if err := rows.Scan(&owner, &id); err != nil {
				return err
			}
			if err := queueCollectionResources(ctx, tx, owner, id); err != nil {
				return err
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO data_resource_seeded VALUES(1)")
		return err
	})
}

func boundedDataText(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	text = text[:limit]
	for !utf8.ValidString(text) {
		text = text[:len(text)-1]
	}
	return text
}

// ResourceSnapshot exposes only the native user's canonical Data resources.
// A plugin-owned collection is indistinguishable from an absent collection.
func (s *Service) ResourceSnapshot(ctx context.Context, ref protocol.ResourceRef) (protocol.ResourceProjection, string, error) {
	if ref.Owner != RecordResourceOwner || !ref.Valid() {
		return protocol.ResourceProjection{}, "", ErrNotFound
	}
	cid, rid := ref.ID, ""
	if ref.Type == "record" || ref.Type == "view" {
		var ok bool
		cid, rid, ok = strings.Cut(ref.ID, ":")
		if !ok || !local.ValidID(rid) {
			return protocol.ResourceProjection{}, "", ErrNotFound
		}
	} else if ref.Type != "collection" {
		return protocol.ResourceProjection{}, "", ErrNotFound
	}
	var projection protocol.ResourceProjection
	var body string
	err := s.recordTransaction(ctx, UserOwner, cid, func(tx *sql.Tx, schema CollectionSchema, table string) error {
		projection = protocol.ResourceProjection{Ref: ref, Title: schema.Collection.Name, Revision: strconv.FormatInt(schema.Collection.Revision, 10), IndexExcluded: schema.Collection.Archived}
		switch ref.Type {
		case "collection":
			for _, f := range schema.Fields {
				body += f.Name + ": " + string(f.Kind) + "\n"
			}
			body = boundedDataText(body, protocol.MaxSearchContentBytes)
		case "record":
			record, err := getRecordInTx(ctx, tx, table, schema.Fields, rid)
			if err != nil {
				return err
			}
			projection.Revision += ":" + strconv.FormatInt(record.Revision, 10)
			projection.Title = rid
			found := false
			var text strings.Builder
			for _, f := range schema.Fields {
				raw := record.Values[f.ID]
				var value string
				if f.Kind == FieldText || f.Kind == FieldLongText {
					_ = json.Unmarshal(raw, &value)
					if !found && value != "" {
						projection.Title = boundedDataText(value, 512)
						found = true
					}
				}
				// Attachments, references and arbitrary JSON are not implicitly searchable content.
				switch f.Kind {
				case FieldText, FieldLongText, FieldNumber, FieldInteger, FieldCheckbox, FieldDate, FieldDateTime, FieldSelect, FieldMultiSelect:
					if value == "" {
						value = string(raw)
					}
					remaining := protocol.MaxSearchContentBytes - text.Len()
					if remaining > 0 {
						text.WriteString(boundedDataText(f.Name+": "+value+"\n", remaining))
					}
				}
			}
			body = text.String()
		case "view":
			var raw string
			if err := tx.QueryRowContext(ctx, "SELECT definition FROM data_views WHERE collection_id=? AND id=?", cid, rid).Scan(&raw); errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			} else if err != nil {
				return err
			}
			var view ViewSpec
			if err := json.Unmarshal([]byte(raw), &view); err != nil {
				return err
			}
			projection.Title = view.Name
			body = view.Name + "\n" + view.Kind
		}
		return nil
	})
	if err != nil {
		return protocol.ResourceProjection{}, "", err
	}
	return projection, body, nil
}

func (s *Service) dataIndexChanges(ctx context.Context, req protocol.IndexChangesRequest) (protocol.IndexChangesPage, error) {
	if !req.Valid() {
		return protocol.IndexChangesPage{}, ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return protocol.IndexChangesPage{}, ErrUnavailable
	}
	var page protocol.IndexChangesPage
	page.Items = make([]protocol.IndexChange, 0, protocol.MaxIndexChanges)
	if err := s.db.QueryRowContext(ctx, "SELECT epoch FROM data_resource_epoch WHERE id=1").Scan(&page.Epoch); err != nil {
		return page, err
	}
	after := req.After
	if req.Epoch != page.Epoch {
		after = 0
	}
	rows, err := s.db.QueryContext(ctx, "SELECT sequence,kind,resource_id FROM data_resource_changes WHERE owner=? AND sequence>? ORDER BY sequence LIMIT ?", UserOwner, after, protocol.MaxIndexChanges)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		var event protocol.IndexChange
		event.Ref.Owner = RecordResourceOwner
		if err := rows.Scan(&event.Sequence, &event.Ref.Type, &event.Ref.ID); err != nil {
			return page, err
		}
		page.Items = append(page.Items, event)
	}
	return page, rows.Err()
}

// RegisterKnowledge attaches Data to the existing resolver, indexing scheduler,
// graph and content-approval policy. It creates no competing knowledge index.
func (s *Service) RegisterKnowledge(scope *lifecycle.Scope, service *knowledge.Service) error {
	owner, err := service.AttachProvider(scope, RecordResourceOwner, func(ctx context.Context, ref protocol.ResourceRef) (knowledge.Resource, error) {
		p, _, err := s.ResourceSnapshot(ctx, ref)
		if errors.Is(err, ErrNotFound) {
			return knowledge.Resource{}, knowledge.ErrNotFound
		}
		if err != nil {
			return knowledge.Resource{}, knowledge.ErrUnavailable
		}
		return knowledge.Resource(p), nil
	}, func(ctx context.Context, ref protocol.ResourceRef) (protocol.ResourceRelations, error) {
		_, _, err := s.ResourceSnapshot(ctx, ref)
		if err != nil {
			return protocol.ResourceRelations{}, err
		}
		result := protocol.ResourceRelations{Source: ref, Edges: make([]protocol.ResourceEdge, 0)}
		if ref.Type == "record" {
			cid, rid, _ := strings.Cut(ref.ID, ":")
			result.Edges = append(result.Edges, protocol.ResourceEdge{Target: protocol.ResourceRef{Owner: RecordResourceOwner, Type: "collection", ID: cid}, Kind: "collection"})
			page, err := s.ListRecordRelations(ctx, UserOwner, cid, rid, 0, protocol.MaxResourceEdges)
			if err != nil {
				return result, err
			}
			if page.NextOffset != nil || len(page.Items) >= protocol.MaxResourceEdges {
				return result, ErrInvalid
			}
			seen := map[protocol.ResourceRef]bool{}
			for _, rel := range page.Items {
				if seen[rel.Target] {
					continue
				}
				seen[rel.Target] = true
				result.Edges = append(result.Edges, protocol.ResourceEdge{Target: rel.Target, Kind: "reference"})
			}
		}
		return result, nil
	})
	if err != nil {
		return err
	}
	if err := owner.AttachSearchContent(func(ctx context.Context, req protocol.ResourceSearchContentRequest) (protocol.ResourceSearchContent, error) {
		p, text, err := s.ResourceSnapshot(ctx, req.Ref)
		if err != nil {
			return protocol.ResourceSearchContent{}, err
		}
		if p.Revision != req.Revision {
			return protocol.ResourceSearchContent{}, ErrRevision
		}
		return protocol.ResourceSearchContent{Ref: req.Ref, Revision: req.Revision, Supported: true, Text: text, Partial: len(text) >= protocol.MaxSearchContentBytes}, nil
	}); err != nil {
		return err
	}
	if err := owner.AttachContent(func(ctx context.Context, req protocol.ResourceContentRequest) (protocol.ResourceContent, error) {
		result := protocol.ResourceContent{Version: req.Version, Ref: req.Ref, Revision: req.Revision, Fragments: make([]protocol.ResourceFragment, 0)}
		if !req.Valid() || len(req.Dependencies) > 0 {
			return result, ErrInvalid
		}
		p, text, err := s.ResourceSnapshot(ctx, req.Ref)
		if err != nil {
			return result, err
		}
		if p.Revision != req.Revision {
			return result, ErrRevision
		}
		result.Supported = true
		result.Fragments = append(result.Fragments, protocol.ResourceFragment{FragmentID: "properties", Kind: protocol.ResourceContentTextKind, Text: boundedDataText(text, req.MaxBytes), Partial: len(text) > req.MaxBytes, Heading: boundedDataText(p.Title, 256)})
		return result, nil
	}); err != nil {
		return err
	}
	return owner.AttachIndexChanges(s.dataIndexChanges)
}
