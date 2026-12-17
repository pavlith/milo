package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Export only owned text. Reference labels, extension attributes, linked
// resources and embedded collection contents are not document/block text.
func (s *Store) KnowledgeSearchContent(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req protocol.ResourceSearchContentRequest
	if protocol.Decode(input, &req) != nil || !req.Ref.Valid() || req.Ref.Owner != ID || !local.ValidID(req.Ref.ID) || req.Revision == "" {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	result := protocol.ResourceSearchContent{Ref: req.Ref, Revision: req.Revision}
	switch req.Ref.Type {
	case "document", "block":
		text, partial, err := s.ownedDocumentText(ctx, req.Ref, req.Revision, false, protocol.MaxSearchContentBytes)
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		result.Text, result.Partial, result.Supported = text, partial, true
	case "record":
		text, partial, err := s.searchRecordText(ctx, req)
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		result.Text, result.Partial, result.Supported = text, partial, true
	case "collection", "view":
		// Metadata only; a view must not copy its result set into the index.
	default:
		return protocol.IntegrationResult{}, local.Invalid()
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}

type projectionText struct {
	out           strings.Builder
	partial       bool
	preserveLines bool
	maxBytes      int
}

func (s *projectionText) append(text string) {
	if s.partial {
		return
	}
	for _, r := range text {
		if unicode.IsControl(r) && !(s.preserveLines && r == '\n') {
			r = ' '
		}
		if s.out.Len()+utf8.RuneLen(r) > s.maxBytes {
			s.partial = true
			return
		}
		s.out.WriteRune(r)
	}
}
func (s *projectionText) result() (string, bool) { return strings.TrimSpace(s.out.String()), s.partial }

func searchDocumentText(raw json.RawMessage) (string, bool, error) {
	return extractOwnedText(raw, "", false, protocol.MaxSearchContentBytes)
}

func (s *Store) ownedDocumentText(ctx context.Context, ref protocol.ResourceRef, expected string, structure bool, maxBytes int) (string, bool, error) {
	var raw, liveView, blockID string
	var revision int
	var err error
	if ref.Type == "document" {
		err = s.QueryRowContext(ctx, "SELECT content,revision FROM documents WHERE id=? AND deleted=0 AND "+standaloneDocument, ref.ID).Scan(&raw, &revision)
	} else {
		blockID = ref.ID
		err = s.QueryRowContext(ctx, `SELECT d.content,d.revision,`+blockLiveViewID+` FROM document_blocks b JOIN documents d ON d.id=b.document_id`+blockLiveViewJoin+`
 WHERE b.id=? AND b.active=1 AND d.deleted=0 AND d.blocks_indexed=1`, ref.ID).Scan(&raw, &revision, &liveView)
	}
	if err != nil {
		return "", false, err
	}
	if blockKnowledgeRevision(revision, liveView) != expected {
		return "", false, local.Unavailable()
	}
	return extractOwnedText(json.RawMessage(raw), blockID, structure, maxBytes)
}

func taskMarker(node map[string]any) string {
	attrs, _ := attributes(node)
	if attrs["checked"] == true {
		return "[x] "
	}
	return "[ ] "
}

func extractOwnedText(raw json.RawMessage, blockID string, structure bool, maxBytes int) (string, bool, error) {
	envelope, err := validatedContent(raw)
	if err != nil {
		return "", false, err
	}
	text := projectionText{preserveLines: structure, maxBytes: maxBytes}
	omitted := false
	found := blockID == ""
	var walk func(map[string]any, bool)
	walk = func(node map[string]any, selected bool) {
		if text.partial {
			return
		}
		kind := node["type"].(string)
		if blockID != "" && addressableBlock(kind) {
			attrs, _ := attributes(node)
			selected = selected || attrs["blockId"] == blockID
			found = found || selected
		}
		if selected {
			if structure && (kind == "collectionEmbed" || kind == "resourceReference") {
				omitted = true
				return
			}
			if kind == "inlineMath" || kind == "blockMath" {
				attrs, _ := attributes(node)
				text.append(" " + attrs["latex"].(string) + " ")
				return
			}
			if kind == "tableOfContents" {
				return
			}
			if kind == "bookmark" {
				attrs, _ := attributes(node)
				text.append(" " + attrs["title"].(string) + " " + attrs["description"].(string) + " ")
				// URLs may contain private query tokens; do not project them.
				return
			}
			if kind == "text" {
				text.append(node["text"].(string))
				return
			}
			if kind == "hardBreak" {
				text.append(" ")
				return
			}
			if addressableBlock(kind) {
				if text.out.Len() > 0 {
					if structure {
						text.append("\n")
					} else {
						text.append(" ")
					}
				}
				if structure {
					switch kind {
					case "heading":
						text.append("Heading: ")
					case "taskItem":
						text.append(taskMarker(node))
					}
				}
			}
		}
		children, _ := node["content"].([]any)
		for _, child := range children {
			walk(child.(map[string]any), selected)
			if text.partial {
				return
			}
		}
	}
	walk(envelope["content"].(map[string]any), blockID == "")
	if !found {
		return "", false, local.Unavailable()
	}
	value, partial := text.result()
	return value, partial || omitted, nil
}

// The collection revision pins both record cells and property definitions.
// Include scalar values and the owning collection title. Linked resources
// are discovered through graph relations and fetched under their own grants.
func (s *Store) searchRecordText(ctx context.Context, req protocol.ResourceSearchContentRequest) (string, bool, error) {
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return "", false, err
	}
	defer tx.Rollback()
	token, err := recordKnowledgeToken(ctx, tx, req.Ref.ID)
	if err != nil {
		return "", false, err
	}
	if token != req.Revision {
		return "", false, local.Unavailable()
	}
	var collectionTitle string
	if err := tx.QueryRowContext(ctx, `SELECT c.title FROM collection_records r JOIN collections c ON c.id=r.collection_id
 WHERE r.id=?`, req.Ref.ID).Scan(&collectionTitle); err != nil {
		return "", false, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT p.name,p.kind,cc.value FROM collection_cells cc JOIN collection_properties p
 ON p.id=cc.property_id AND p.collection_id=cc.collection_id
 WHERE cc.record_id=? AND p.deleted=0 AND p.kind<>'reference' ORDER BY p.position,p.id LIMIT ?`, req.Ref.ID, maxCollectionProperties)
	if err != nil {
		return "", false, err
	}
	defer rows.Close()
	text := projectionText{maxBytes: protocol.MaxSearchContentBytes}
	text.append(collectionTitle + "\n")
	for rows.Next() {
		var name, kind, raw string
		if err := rows.Scan(&name, &kind, &raw); err != nil {
			return "", false, err
		}
		normalized, err := NormalizeCellValue(kind, json.RawMessage(raw))
		if err != nil {
			return "", false, err
		}
		value := string(normalized)
		if kind == "text" || kind == "date" {
			if err := json.Unmarshal(normalized, &value); err != nil {
				return "", false, err
			}
		}
		text.append(name + ": " + value + "\n")
		if text.partial {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return "", false, err
	}
	if err := rows.Close(); err != nil {
		return "", false, err
	}
	bodyPartial, err := appendRecordBody(ctx, tx, req.Ref.ID, &text)
	if err != nil {
		return "", false, err
	}
	value, partial := text.result()
	return value, partial || bodyPartial, nil
}
