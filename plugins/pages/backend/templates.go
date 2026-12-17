package backend

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Templates are isolated snapshots, not documents or records. Their blocks are
// validated by Pages but enter the public block catalog only on instantiation.
const templateSchema = `
CREATE TABLE collection_templates (
 id TEXT PRIMARY KEY NOT NULL,
 collection_id TEXT NOT NULL REFERENCES collections(id),
 title TEXT NOT NULL,
 description TEXT NOT NULL DEFAULT '',
 icon TEXT NOT NULL DEFAULT '',
 cover TEXT NOT NULL DEFAULT '',
 wide INTEGER NOT NULL DEFAULT 0 CHECK(wide IN (0,1)),
 small INTEGER NOT NULL DEFAULT 0 CHECK(small IN (0,1)),
 position INTEGER NOT NULL DEFAULT 0,
 is_default INTEGER NOT NULL DEFAULT 0 CHECK(is_default IN (0,1)),
 revision INTEGER NOT NULL CHECK(revision>0),
 created INTEGER NOT NULL,
 updated INTEGER NOT NULL,
 deleted INTEGER NOT NULL DEFAULT 0 CHECK(deleted IN (0,1)),
 content TEXT NOT NULL CHECK(json_valid(content)),
 cells TEXT NOT NULL DEFAULT '[]' CHECK(json_valid(cells)),
 kinds TEXT NOT NULL DEFAULT '{}' CHECK(json_valid(kinds)),
 links TEXT NOT NULL DEFAULT '[]' CHECK(json_valid(links)),
 source_record TEXT NOT NULL DEFAULT '',
 source_document TEXT NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX collection_template_default ON collection_templates(collection_id) WHERE deleted=0 AND is_default=1;
CREATE INDEX collection_template_order ON collection_templates(collection_id,deleted,position,id);
CREATE TRIGGER collection_template_retire AFTER UPDATE OF deleted ON collections
 WHEN OLD.deleted=0 AND NEW.deleted=1 BEGIN
 UPDATE collection_templates SET deleted=1,is_default=0,revision=revision+1,content='{}',cells='[]',kinds='{}',links='[]',updated=NEW.updated WHERE collection_id=NEW.id AND deleted=0;
END;
`
const maxCollectionTemplates = 32
const emptyTemplateBody = `{"version":1,"content":{"type":"doc","content":[{"type":"paragraph"}]}}`

type TemplateLinks struct {
	RelationID string   `json:"relationId"`
	TargetIDs  []string `json:"targetIds"`
}
type CollectionTemplate struct {
	Summary
	CollectionID                 string          `json:"collectionId"`
	Description                  string          `json:"description"`
	Icon                         string          `json:"icon"`
	Cover                        string          `json:"cover"`
	Wide                         bool            `json:"wide"`
	Small                        bool            `json:"small"`
	Position                     int             `json:"position"`
	Default                      bool            `json:"default"`
	Cells                        []CellChange    `json:"cells"`
	Links                        []TemplateLinks `json:"links"`
	Diagnostics                  []string        `json:"diagnostics"`
	content                      json.RawMessage
	kinds                        map[string]string
	sourceRecord, sourceDocument string
}
type TemplateRef struct {
	Ref
	TemplateID       string `json:"templateId"`
	TemplateRevision int    `json:"templateRevision"`
}
type TemplateSaveRequest struct {
	TemplateRef
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Icon        string          `json:"icon"`
	Cover       string          `json:"cover"`
	Wide        bool            `json:"wide"`
	Small       bool            `json:"small"`
	Position    int             `json:"position"`
	Cells       []CellChange    `json:"cells"`
	Links       []TemplateLinks `json:"links"`
}
type TemplateCopyRequest struct {
	TemplateRef
	NewTemplateID string `json:"newTemplateId"`
	Title         string `json:"title"`
}
type RecordTemplateRequest struct {
	DuplicateRecordRequest
	TemplateID string `json:"templateId"`
}
type InstantiateTemplateRequest struct {
	TemplateRef
	RecordID   string       `json:"recordId"`
	DocumentID string       `json:"documentId"`
	Title      string       `json:"title"`
	Changes    []CellChange `json:"changes"`
}

func validTemplateRef(req TemplateRef) bool {
	return validCollectionRevision(req.Ref) && local.ValidID(req.TemplateID) && req.TemplateRevision >= 0
}
func validTemplateMetadata(req TemplateSaveRequest) bool {
	if !validTemplateRef(req.TemplateRef) || !validSaveHeader(Ref{ID: req.TemplateID}, strings.TrimSpace(req.Title)) || !local.TextOK(req.Description, 2048) || strings.ContainsFunc(req.Description, unicode.IsControl) || !local.TextOK(req.Icon, 32) || strings.ContainsFunc(req.Icon, unicode.IsControl) || req.Position < 0 || req.Position > 1000000 || len(req.Cells) > maxCollectionProperties || len(req.Links) > maxCollectionRelations {
		return false
	}
	if req.Cover != "" {
		ref, err := protocol.ParseResourceRef(req.Cover)
		if err != nil || ref.Owner != "pavlith.drive" || ref.Type != "entry" {
			return false
		}
	}
	return true
}

func readTemplate(ctx context.Context, tx interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, collection, id string) (CollectionTemplate, error) {
	var t CollectionTemplate
	var raw, cells, kinds, links string
	err := tx.QueryRowContext(ctx, `SELECT t.id,t.revision,t.title,t.created,t.updated,t.collection_id,t.description,t.icon,t.cover,t.wide,t.small,t.position,t.is_default,t.content,t.cells,t.kinds,t.links,t.source_record,t.source_document
 FROM collection_templates t JOIN collections c ON c.id=t.collection_id WHERE t.id=? AND t.collection_id=? AND t.deleted=0 AND c.deleted=0`, id, collection).Scan(&t.ID, &t.Revision, &t.Title, &t.Created, &t.Updated, &t.CollectionID, &t.Description, &t.Icon, &t.Cover, &t.Wide, &t.Small, &t.Position, &t.Default, &raw, &cells, &kinds, &links, &t.sourceRecord, &t.sourceDocument)
	if err != nil {
		return t, err
	}
	t.content = json.RawMessage(raw)
	for _, pair := range []struct {
		raw  string
		dest any
	}{{cells, &t.Cells}, {kinds, &t.kinds}, {links, &t.Links}} {
		if err = json.Unmarshal([]byte(pair.raw), pair.dest); err != nil {
			return t, err
		}
	}
	t.Diagnostics = []string{}
	return t, nil
}

// Reject stale types and deleted targets; never silently coerce or drop values.
// IDs in diagnostics identify settings that must be explicitly repaired.
func validateTemplateValues(ctx context.Context, tx *sql.Tx, t *CollectionTemplate) ([]CellChange, error) {
	props, err := readProperties(ctx, tx, t.CollectionID)
	if err != nil {
		return nil, err
	}
	kinds := map[string]string{}
	for _, p := range props {
		kinds[p.ID] = p.Kind
	}
	for _, cell := range t.Cells {
		if kinds[cell.PropertyID] == "" || kinds[cell.PropertyID] != t.kinds[cell.PropertyID] {
			t.Diagnostics = append(t.Diagnostics, "property:"+cell.PropertyID)
		}
	}
	patch := []CellChange{}
	if len(t.Cells) > 0 {
		patch, err = NormalizeCellChanges(props, t.Cells)
	}
	if err != nil {
		if len(t.Diagnostics) == 0 {
			t.Diagnostics = append(t.Diagnostics, "cells")
		}
		return nil, nil
	}
	seen := map[string]bool{}
	for _, link := range t.Links {
		var relation CollectionRelation
		err := tx.QueryRowContext(ctx, `SELECT r.target_collection_id,r.cardinality FROM collection_relations r JOIN collections c ON c.id=r.target_collection_id WHERE r.collection_id=? AND r.id=? AND r.deleted=0 AND c.deleted=0`, t.CollectionID, link.RelationID).Scan(&relation.TargetCollectionID, &relation.Cardinality)
		if errors.Is(err, sql.ErrNoRows) {
			t.Diagnostics = append(t.Diagnostics, "relation:"+link.RelationID)
			continue
		}
		if err != nil {
			return nil, err
		}
		if seen[link.RelationID] || len(link.TargetIDs) > maxRelationTargets || (relation.Cardinality == "one" && len(link.TargetIDs) > 1) {
			t.Diagnostics = append(t.Diagnostics, "relation:"+link.RelationID)
			continue
		}
		seen[link.RelationID] = true
		targets := map[string]bool{}
		for _, id := range link.TargetIDs {
			if !local.ValidID(id) || targets[id] {
				t.Diagnostics = append(t.Diagnostics, "target:"+id)
				continue
			}
			targets[id] = true
			var live bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM collection_records r JOIN collections c ON c.id=r.collection_id WHERE r.id=? AND c.id=? AND r.deleted=0 AND c.deleted=0)`, id, relation.TargetCollectionID).Scan(&live); err != nil {
				return nil, err
			}
			if !live {
				t.Diagnostics = append(t.Diagnostics, "target:"+id)
			}
		}
	}
	return patch, nil
}
func (s *Store) GetTemplate(ctx context.Context, req TemplateRef) (*CollectionTemplate, error) {
	if !validTemplateRef(req) {
		return nil, local.Invalid()
	}
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = checkCollectionRevision(ctx, tx, req.Ref); err != nil {
		return nil, err
	}
	t, err := readTemplate(ctx, tx, req.ID, req.TemplateID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if _, err = validateTemplateValues(ctx, tx, &t); err != nil {
		return nil, err
	}
	return &t, nil
}
func (s *Store) ListTemplates(ctx context.Context, req Ref) ([]CollectionTemplate, error) {
	if !validCollectionRevision(req) {
		return nil, local.Invalid()
	}
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = checkCollectionRevision(ctx, tx, req); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, "SELECT id FROM collection_templates WHERE collection_id=? AND deleted=0 ORDER BY position,id LIMIT ?", req.ID, maxCollectionTemplates)
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	result := []CollectionTemplate{}
	for _, id := range ids {
		t, err := readTemplate(ctx, tx, req.ID, id)
		if err != nil {
			return nil, err
		}
		if _, err = validateTemplateValues(ctx, tx, &t); err != nil {
			return nil, err
		}
		t.Cells = []CellChange{}
		t.Links = []TemplateLinks{}
		result = append(result, t)
	}
	return result, nil
}
func insertTemplate(ctx context.Context, tx *sql.Tx, t CollectionTemplate) error {
	var count int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM collection_templates WHERE collection_id=? AND deleted=0", t.CollectionID).Scan(&count); err != nil {
		return err
	}
	if count >= maxCollectionTemplates {
		return local.Invalid()
	}
	cells, err := json.Marshal(t.Cells)
	if err != nil {
		return err
	}
	kinds, err := json.Marshal(t.kinds)
	if err != nil {
		return err
	}
	links, err := json.Marshal(t.Links)
	if err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	return local.Changed(tx.ExecContext(ctx, `INSERT INTO collection_templates(id,collection_id,title,description,icon,cover,wide,small,position,revision,created,updated,content,cells,kinds,links,source_record,source_document)
 VALUES(?,?,?,?,?,?,?,?,?,1,?,?,?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING`, t.ID, t.CollectionID, t.Title, t.Description, t.Icon, t.Cover, t.Wide, t.Small, t.Position, now, now, string(t.content), string(cells), string(kinds), string(links), t.sourceRecord, t.sourceDocument))
}
func (s *Store) SaveTemplate(ctx context.Context, req TemplateSaveRequest) error {
	if !validTemplateMetadata(req) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
		props, err := readProperties(ctx, tx, req.ID)
		if err != nil {
			return err
		}
		t := CollectionTemplate{Summary: Summary{Ref: Ref{ID: req.TemplateID}, Title: strings.TrimSpace(req.Title)}, CollectionID: req.ID, Description: req.Description, Icon: req.Icon, Cover: req.Cover, Wide: req.Wide, Small: req.Small, Position: req.Position, Cells: req.Cells, Links: req.Links, kinds: map[string]string{}, content: json.RawMessage(emptyTemplateBody)}
		if t.Cells == nil {
			t.Cells = []CellChange{}
		}
		if t.Links == nil {
			t.Links = []TemplateLinks{}
		}
		for _, p := range props {
			t.kinds[p.ID] = p.Kind
		}
		patch, err := validateTemplateValues(ctx, tx, &t)
		if err != nil {
			return err
		}
		if len(t.Diagnostics) > 0 {
			return local.Invalid()
		}
		t.Cells = patch
		if req.TemplateRevision == 0 {
			return insertTemplate(ctx, tx, t)
		}
		cells, _ := json.Marshal(t.Cells)
		kinds, _ := json.Marshal(t.kinds)
		links, _ := json.Marshal(t.Links)
		return local.Changed(tx.ExecContext(ctx, `UPDATE collection_templates SET title=?,description=?,icon=?,cover=?,wide=?,small=?,position=?,cells=?,kinds=?,links=?,revision=revision+1,updated=? WHERE id=? AND collection_id=? AND revision=? AND deleted=0`, t.Title, t.Description, t.Icon, t.Cover, t.Wide, t.Small, t.Position, string(cells), string(kinds), string(links), time.Now().UnixMilli(), req.TemplateID, req.ID, req.TemplateRevision))
	})
}
func (s *Store) DeleteTemplate(ctx context.Context, req TemplateRef) error {
	if !validTemplateRef(req) || req.TemplateRevision < 1 {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
		return local.Changed(tx.ExecContext(ctx, `UPDATE collection_templates SET deleted=1,is_default=0,content='{}',cells='[]',kinds='{}',links='[]',revision=revision+1,updated=? WHERE id=? AND collection_id=? AND revision=? AND deleted=0`, time.Now().UnixMilli(), req.TemplateID, req.ID, req.TemplateRevision))
	})
}

// Empty TemplateID clears the default; collection CAS pins the previous choice.
func (s *Store) SetDefaultTemplate(ctx context.Context, req TemplateRef) error {
	if !validCollectionRevision(req.Ref) || (req.TemplateID != "" && (!local.ValidID(req.TemplateID) || req.TemplateRevision < 1)) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
		if req.TemplateID != "" {
			t, err := readTemplate(ctx, tx, req.ID, req.TemplateID)
			if err != nil {
				return err
			}
			if t.Revision != req.TemplateRevision {
				return local.Unavailable()
			}
		}
		now := time.Now().UnixMilli()
		if _, err := tx.ExecContext(ctx, "UPDATE collection_templates SET is_default=0,revision=revision+1,updated=? WHERE collection_id=? AND deleted=0 AND is_default=1 AND id<>?", now, req.ID, req.TemplateID); err != nil {
			return err
		}
		if req.TemplateID == "" {
			return nil
		}
		return local.Changed(tx.ExecContext(ctx, "UPDATE collection_templates SET is_default=1,revision=revision+1,updated=? WHERE id=? AND collection_id=? AND revision=? AND deleted=0", now, req.TemplateID, req.ID, req.TemplateRevision))
	})
}
func (s *Store) DuplicateTemplate(ctx context.Context, req TemplateCopyRequest) error {
	if !validTemplateRef(req.TemplateRef) || req.TemplateRevision < 1 || req.NewTemplateID == req.TemplateID || !validSaveHeader(Ref{ID: req.NewTemplateID}, strings.TrimSpace(req.Title)) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
		t, err := readTemplate(ctx, tx, req.ID, req.TemplateID)
		if err != nil {
			return err
		}
		if t.Revision != req.TemplateRevision {
			return local.Unavailable()
		}
		refs := copyReferences{}
		t.content, _, err = clonePageBody(t.content, &refs)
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
		return insertTemplate(ctx, tx, t)
	})
}
func (s *Store) SaveTemplateBody(ctx context.Context, req BeginWrite, raw json.RawMessage) error {
	if !validSaveHeader(req.Ref, strings.TrimSpace(req.Title)) || req.Revision < 1 || !validCollectionRevision(Ref{ID: req.TemplateCollection, Revision: req.CollectionRevision}) {
		return local.Invalid()
	}
	body, _, err := prepareBlocks(raw, true)
	if err != nil {
		return err
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := checkCollectionRevision(ctx, tx, Ref{ID: req.TemplateCollection, Revision: req.CollectionRevision}); err != nil {
			return err
		}
		return local.Changed(tx.ExecContext(ctx, "UPDATE collection_templates SET content=?,title=?,revision=revision+1,updated=? WHERE id=? AND collection_id=? AND revision=? AND deleted=0", string(body), strings.TrimSpace(req.Title), time.Now().UnixMilli(), req.ID, req.TemplateCollection, req.Revision))
	})
}
func (s *Store) TemplateReadHeader(ctx context.Context, req TemplateRef) (*ReadHeader, error) {
	if !validTemplateRef(req) {
		return nil, local.Invalid()
	}
	var h ReadHeader
	err := s.QueryRowContext(ctx, `SELECT t.id,t.revision,t.title,t.created,t.updated,length(CAST(t.content AS BLOB)) FROM collection_templates t JOIN collections c ON c.id=t.collection_id WHERE t.id=? AND c.id=? AND c.revision=? AND c.deleted=0 AND t.deleted=0`, req.TemplateID, req.ID, req.Revision).Scan(append(summaryArgs(&h.Summary), &h.Size)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &h, err
}
func (s *Store) TemplateRead(ctx context.Context, req ReadRequest) (ReadReply, error) {
	if !local.ValidID(req.ID) || req.Revision < 1 || req.Offset < 0 || req.Offset >= MaxContentBytes {
		return ReadReply{}, local.Invalid()
	}
	reply := ReadReply{Ref: req.Ref, Offset: req.Offset}
	var chunk []byte
	err := s.QueryRowContext(ctx, `SELECT length(CAST(t.content AS BLOB)),substr(CAST(t.content AS BLOB),?,?) FROM collection_templates t JOIN collections c ON c.id=t.collection_id WHERE t.id=? AND t.revision=? AND t.deleted=0 AND c.deleted=0`, req.Offset+1, ReadChunkBytes, req.ID, req.Revision).Scan(&reply.Size, &chunk)
	if err != nil {
		return reply, err
	}
	if req.Offset >= reply.Size || reply.Size > MaxContentBytes || len(chunk) != min(ReadChunkBytes, reply.Size-req.Offset) {
		return reply, local.Invalid()
	}
	reply.Data = base64.StdEncoding.EncodeToString(chunk)
	return reply, nil
}
