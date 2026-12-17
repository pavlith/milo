package backend

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
)

func (s *Store) CreateTemplateFromRecord(ctx context.Context, req RecordTemplateRequest) error {
	if !validCollectionRevision(req.Ref) || !local.ValidID(req.RecordID) || req.RecordRevision < 1 || req.DocumentRevision < 0 || !validSaveHeader(Ref{ID: req.TemplateID}, strings.TrimSpace(req.Title)) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
		t := CollectionTemplate{Summary: Summary{Ref: Ref{ID: req.TemplateID}, Title: strings.TrimSpace(req.Title)}, CollectionID: req.ID, Cells: []CellChange{}, Links: []TemplateLinks{}, kinds: map[string]string{}, sourceRecord: req.RecordID}
		var raw string
		var revision int
		err := tx.QueryRowContext(ctx, `SELECT coalesce(p.document_id,''),coalesce(d.content,?),coalesce(d.revision,0),coalesce(o.icon,''),coalesce(o.cover,''),coalesce(o.wide,0),coalesce(o.small,0)
 FROM collection_records r LEFT JOIN record_pages p ON p.record_id=r.id LEFT JOIN documents d ON d.id=p.document_id AND d.deleted=0 LEFT JOIN page_options o ON o.id=d.id
 WHERE r.id=? AND r.collection_id=? AND r.revision=? AND r.deleted=0`, emptyTemplateBody, req.RecordID, req.ID, req.RecordRevision).Scan(&t.sourceDocument, &raw, &revision, &t.Icon, &t.Cover, &t.Wide, &t.Small)
		if err != nil {
			return err
		}
		if revision != req.DocumentRevision {
			return local.Unavailable()
		}
		refs := copyReferences{}
		t.content, _, err = clonePageBody(json.RawMessage(raw), &refs)
		if err != nil {
			return err
		}
		props, err := readProperties(ctx, tx, req.ID)
		if err != nil {
			return err
		}
		for _, p := range props {
			t.kinds[p.ID] = p.Kind
		}
		rows, err := tx.QueryContext(ctx, `SELECT v.property_id,v.value FROM collection_cells v JOIN collection_properties p ON p.collection_id=v.collection_id AND p.id=v.property_id WHERE v.record_id=? AND p.deleted=0 ORDER BY p.position,p.id`, req.RecordID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var cell CellChange
			var raw string
			if err = rows.Scan(&cell.PropertyID, &raw); err != nil {
				rows.Close()
				return err
			}
			cell.Value = json.RawMessage(raw)
			if t.kinds[cell.PropertyID] == "reference" {
				var uri string
				if err = json.Unmarshal(cell.Value, &uri); err != nil {
					rows.Close()
					return err
				}
				cell.Value, _ = json.Marshal(refs.rewrite(uri))
			}
			t.Cells = append(t.Cells, cell)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		rows, err = tx.QueryContext(ctx, `SELECT l.relation_id,l.target_record_id FROM collection_record_links l JOIN collection_relations d ON d.id=l.relation_id AND d.deleted=0 JOIN collection_records r ON r.id=l.target_record_id AND r.deleted=0 JOIN collections c ON c.id=r.collection_id AND c.deleted=0 WHERE l.record_id=? ORDER BY l.relation_id,l.target_record_id`, req.RecordID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var relation, target string
			if err = rows.Scan(&relation, &target); err != nil {
				rows.Close()
				return err
			}
			n := len(t.Links)
			if n == 0 || t.Links[n-1].RelationID != relation {
				t.Links = append(t.Links, TemplateLinks{RelationID: relation, TargetIDs: []string{}})
				n++
			}
			t.Links[n-1].TargetIDs = append(t.Links[n-1].TargetIDs, target)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		if _, err = validateTemplateValues(ctx, tx, &t); err != nil {
			return err
		}
		if len(t.Diagnostics) > 0 {
			return local.Invalid()
		}
		return insertTemplate(ctx, tx, t)
	})
}

// The caller owns the transaction and has checked/bumped the collection CAS.
// This shared path also implements ordinary creation with the default template.
func instantiateTemplate(ctx context.Context, tx *sql.Tx, req InstantiateTemplateRequest) error {
	t, err := readTemplate(ctx, tx, req.ID, req.TemplateID)
	if err != nil {
		return err
	}
	if t.Revision != req.TemplateRevision {
		return local.Unavailable()
	}
	patch, err := validateTemplateValues(ctx, tx, &t)
	if err != nil {
		return err
	}
	if len(t.Diagnostics) > 0 {
		return local.Unavailable()
	}
	props, err := readProperties(ctx, tx, req.ID)
	if err != nil {
		return err
	}
	overrides := []CellChange{}
	if len(req.Changes) > 0 {
		overrides, err = NormalizeCellChanges(props, req.Changes)
	}
	if err != nil {
		return err
	}
	values := map[string]json.RawMessage{}
	for _, cell := range patch {
		values[cell.PropertyID] = cell.Value
	}
	for _, cell := range overrides {
		values[cell.PropertyID] = cell.Value
	}
	var count int
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM collection_records WHERE collection_id=? AND deleted=0", req.ID).Scan(&count); err != nil {
		return err
	}
	if count >= maxCollectionRecords {
		return local.Invalid()
	}
	refs := copyReferences{record: t.sourceRecord, newRecord: req.RecordID, document: t.sourceDocument, newDocument: req.DocumentID}
	body, entries, err := clonePageBody(t.content, &refs)
	if err != nil {
		return err
	}
	if err = insertDocument(ctx, tx, req.DocumentID, strings.TrimSpace(req.Title), body); err != nil {
		return err
	}
	if err = replaceBlocks(ctx, tx, req.DocumentID, entries); err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	if err = local.Changed(tx.ExecContext(ctx, `INSERT INTO collection_records(id,collection_id,title,title_key,revision,created,updated) VALUES(?,?,?,?,1,?,?) ON CONFLICT(id) DO NOTHING`, req.RecordID, req.ID, strings.TrimSpace(req.Title), strings.ToLower(strings.TrimSpace(req.Title)), now, now)); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO record_pages(record_id,document_id) VALUES(?,?)", req.RecordID, req.DocumentID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO page_options(id,icon,cover,wide,small) VALUES(?,?,?,?,?)", req.DocumentID, t.Icon, t.Cover, t.Wide, t.Small); err != nil {
		return err
	}
	for _, p := range props {
		value := values[p.ID]
		if len(value) == 0 || string(value) == "null" {
			continue
		}
		if p.Kind == "reference" {
			var uri string
			if err = json.Unmarshal(value, &uri); err != nil {
				return err
			}
			value, _ = json.Marshal(refs.rewrite(uri))
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO collection_cells(collection_id,record_id,property_id,value) VALUES(?,?,?,?)", req.ID, req.RecordID, p.ID, string(value)); err != nil {
			return err
		}
	}
	for _, link := range t.Links {
		relation, err := readRelation(ctx, tx, req.ID, link.RelationID)
		if err != nil {
			return err
		}
		for _, target := range link.TargetIDs {
			if _, err = tx.ExecContext(ctx, "INSERT INTO collection_record_links(collection_id,relation_id,record_id,target_collection_id,target_record_id) VALUES(?,?,?,?,?)", req.ID, link.RelationID, req.RecordID, relation.TargetCollectionID, target); err != nil {
				return err
			}
		}
	}
	return nil
}
func (s *Store) CreateRecordFromTemplate(ctx context.Context, req InstantiateTemplateRequest) error {
	if !validTemplateRef(req.TemplateRef) || req.TemplateRevision < 1 || !validSaveHeader(Ref{ID: req.RecordID}, strings.TrimSpace(req.Title)) || !local.ValidID(req.DocumentID) || len(req.Changes) > maxCollectionProperties {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
		return instantiateTemplate(ctx, tx, req)
	})
}

func newPageIdentity() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(id[:]), nil
}

type TemplateRecoveryCopyRequest struct {
	TemplateCopyRequest
	Token string `json:"token"`
}

// Conflict recovery copies a checkpoint to another isolated template. No draft
// bytes pass through an ordinary document action or become a searchable page.
func (s *Store) CopyTemplateRecovery(ctx context.Context, req TemplateRecoveryCopyRequest) error {
	if !validTemplateRef(req.TemplateRef) || req.TemplateRevision < 0 || !local.ValidID(req.Token) || req.NewTemplateID == req.TemplateID || !validSaveHeader(Ref{ID: req.NewTemplateID}, strings.TrimSpace(req.Title)) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
		t, err := readTemplate(ctx, tx, req.ID, req.TemplateID)
		if errors.Is(err, sql.ErrNoRows) && req.TemplateRevision == 0 {
			// A deleted template can still have an independently durable draft.
			// Recover its body/presentation without reviving deleted defaults.
			t = CollectionTemplate{CollectionID: req.ID, Cells: []CellChange{}, Links: []TemplateLinks{}, kinds: map[string]string{}}
			err = tx.QueryRowContext(ctx, "SELECT icon,cover,wide,small,source_record,source_document FROM collection_templates WHERE id=? AND collection_id=? AND deleted=1", req.TemplateID, req.ID).Scan(&t.Icon, &t.Cover, &t.Wide, &t.Small, &t.sourceRecord, &t.sourceDocument)
		} else if err == nil && t.Revision != req.TemplateRevision {
			return local.Unavailable()
		}
		if err != nil {
			return err
		}
		var raw string
		if err = tx.QueryRowContext(ctx, "SELECT content FROM page_recovery WHERE id=? AND token=?", "template:"+req.TemplateID, req.Token).Scan(&raw); err != nil {
			return err
		}
		refs := copyReferences{}
		t.content, _, err = clonePageBody(json.RawMessage(raw), &refs)
		if err != nil {
			return err
		}
		for i, cell := range t.Cells {
			if t.kinds[cell.PropertyID] == "reference" {
				var uri string
				if err = json.Unmarshal(cell.Value, &uri); err != nil {
					return err
				}
				t.Cells[i].Value, _ = json.Marshal(refs.rewrite(uri))
			}
		}
		t.ID = req.NewTemplateID
		t.Title = strings.TrimSpace(req.Title)
		t.Default = false
		if err = insertTemplate(ctx, tx, t); err != nil {
			return err
		}
		return local.Changed(tx.ExecContext(ctx, "DELETE FROM page_recovery WHERE id=? AND token=?", "template:"+req.TemplateID, req.Token))
	})
}
