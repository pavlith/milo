package backend

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

type referenceMatch struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type referenceSearch struct {
	Type   string `json:"type"`
	Search string `json:"search"`
}

// Reference resolution is read-only. The canonical record route materializes its body only on open.
func (s *Store) referenceTarget(ctx context.Context, kind, id string) (referenceMatch, *protocol.Reference, error) {
	if !local.ValidID(id) {
		return referenceMatch{}, nil, local.Invalid()
	}
	action := &protocol.Reference{ID: ID + ".open", Args: map[string]string{"resource": id}}
	var title string
	switch kind {
	case "document":
		item, err := s.Metadata(ctx, id)
		if err != nil || item == nil {
			return referenceMatch{}, nil, err
		}
		title = item.Title
		action.Args["resource"], err = s.documentEditorResource(ctx,id)
		if err != nil { return referenceMatch{},nil,err }
	case "block":
		item, err := s.BlockMetadata(ctx, id)
		if err != nil || item == nil {
			return referenceMatch{}, nil, err
		}
		title = item.Title
		action.Args["resource"], err = s.documentEditorResource(ctx,item.DocumentID)
		if err != nil { return referenceMatch{},nil,err }
		action.Args["anchor"] = item.ID
	case "collection":
		item, err := s.CollectionMetadata(ctx, id)
		if err != nil || item == nil {
			return referenceMatch{}, nil, err
		}
		title = item.Title
		action.ID = ID + ".collection-open"
	case "view":
		item, err := s.ViewMetadata(ctx, id)
		if err != nil || item == nil {
			return referenceMatch{}, nil, err
		}
		title = item.Title
		action.ID = ID + ".collection-open"
		action.Args["resource"], action.Args["anchor"] = item.CollectionID, "view:"+item.ID
	case "record":
		item, err := s.RecordMetadata(ctx, id)
		if err != nil || item == nil {
			return referenceMatch{}, nil, err
		}
		title = item.Title
		action.Args["resource"] = recordEditorResource(item.ID)
	default:
		return referenceMatch{}, nil, local.Invalid()
	}
	return referenceMatch{ID: id, Name: title}, action, nil
}

func (s *Store) referenceMatches(ctx context.Context, req referenceSearch) ([]referenceMatch, error) {
	term := strings.TrimSpace(req.Search)
	if term == "" || !local.TextOK(term, 192) {
		return nil, local.Invalid()
	}
	switch req.Type {
	case "document", "block", "collection", "record", "view":
	default:
		return nil, local.Invalid()
	}
	items := []referenceMatch{}
	if strings.HasPrefix(term, "milo://") {
		ref, err := protocol.ParseResourceRef(term)
		if err != nil || ref.Owner != ID || ref.Type != req.Type || !local.ValidID(ref.ID) {
			return items, nil
		}
		term = ref.ID
	}
	if local.ValidID(term) {
		match, action, err := s.referenceTarget(ctx, req.Type, term)
		if err == nil && action != nil {
			items = append(items, match)
		}
		return items, err
	}
	switch req.Type {
	case "block":
		// Exact addresses only; never search or export block body text.
		return items, nil
	case "document", "collection":
		list := s.List
		if req.Type == "collection" {
			list = s.ListCollections
		}
		page, err := list(ctx, ListRequest{Search: term})
		if err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			items = append(items, referenceMatch{ID: item.ID, Name: item.Title})
		}
	case "record", "view":
		query := `SELECT r.id,r.title FROM collection_records r
 JOIN collections c ON c.id=r.collection_id
 WHERE r.deleted=0 AND c.deleted=0 AND instr(r.title_key,?)>0
 ORDER BY r.title_key,r.id LIMIT ?`
		if req.Type == "view" {
			query = `SELECT v.id,v.title FROM collection_views v
 JOIN collections c ON c.id=v.collection_id
 WHERE v.deleted=0 AND c.deleted=0 AND instr(v.title_key,?)>0
 ORDER BY v.title_key,v.id LIMIT ?`
		}
		rows, err := s.QueryContext(ctx, query, strings.ToLower(term), pageSize)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var item referenceMatch
			if err := rows.Scan(&item.ID, &item.Name); err != nil {
				return nil, err
			}
			items = append(items, item)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return items, nil
}

func searchReferences(kind string) func(*Store, context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
	return func(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
		var req struct {
			Search string `json:"search"`
		}
		if protocol.Decode(input, &req) != nil {
			return protocol.IntegrationResult{}, local.Invalid()
		}
		items, err := s.referenceMatches(ctx, referenceSearch{Type: kind, Search: req.Search})
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		value, err := json.Marshal(items)
		return protocol.IntegrationResult{Value: value}, err
	}
}

func openReference(kind string) func(*Store, context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
	return func(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
		var req documentID
		if protocol.Decode(input, &req) != nil {
			return protocol.IntegrationResult{}, local.Invalid()
		}
		_, action, err := s.referenceTarget(ctx, kind, req.ID)
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		if action == nil {
			return protocol.IntegrationResult{}, local.Unavailable()
		}
		return protocol.IntegrationResult{Action: action}, nil
	}
}
