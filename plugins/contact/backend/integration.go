package backend

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func contactIntegrations() map[string]func(*Store, context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
	return map[string]func(*Store, context.Context, json.RawMessage) (protocol.IntegrationResult, error){
		"recipient-search": searchRecipients,
		"recipient-find":   emailRecipients(false),
		"recipient-open":   emailRecipients(true),
		"recipient-add":    addRecipient,
		"reference-search": searchReferences,
		"reference-open":   openReference,
		"knowledge-resolve": resolveKnowledge,
		"knowledge-resource-content": knowledgeContent,
		"knowledge-index-changes": knowledgeIndexChanges,
	}
}

type referenceMatch struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func searchReferences(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req struct {
		Search string `json:"search"`
	}
	if protocol.Decode(input, &req) != nil || !textOK(req.Search, 192) {
		return protocol.IntegrationResult{}, invalid()
	}
	search := strings.TrimSpace(req.Search)
	if search == "" {
		return protocol.IntegrationResult{}, invalid()
	}
	id := search
	if strings.HasPrefix(search, "milo://") {
		ref, err := protocol.ParseResourceRef(search)
		if err != nil || ref.Owner != ID || ref.Type != "contact" {
			return protocol.IntegrationResult{Value: json.RawMessage("[]")}, nil
		}
		id = ref.ID
	}
	var exact string
	if validID(id) {
		exact = id
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,name FROM contacts
 WHERE instr(name_key,?)>0 OR (?<>'' AND id=coalesce((SELECT contact FROM contact_aliases WHERE old_id=?),?))
 ORDER BY name_key,id LIMIT ?`, strings.ToLower(search), exact, exact, exact, pageSize)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	defer rows.Close()
	items := []referenceMatch{}
	for rows.Next() {
		var entry referenceMatch
		if err := rows.Scan(&entry.ID, &entry.Name); err != nil {
			return protocol.IntegrationResult{}, err
		}
		items = append(items, entry)
	}
	if err := rows.Err(); err != nil {
		return protocol.IntegrationResult{}, err
	}
	value, err := json.Marshal(items)
	return protocol.IntegrationResult{Value: value}, err
}

func openReference(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req reference
	if protocol.Decode(input, &req) != nil {
		return protocol.IntegrationResult{}, invalid()
	}
	contact, err := s.Contact(ctx, req.ID)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	if contact == nil {
		return protocol.IntegrationResult{}, unavailable()
	}
	return openContact(contact.ID), nil
}

func searchRecipients(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req struct {
		Search string `json:"search"`
	}
	if protocol.Decode(input, &req) != nil || len(req.Search) > 192 {
		return protocol.IntegrationResult{}, invalid()
	}
	items, err := s.Recipients(ctx, req.Search, false)
	return recipientResult(items, err)
}

func emailRecipients(open bool) func(*Store, context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
	return func(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
		var req struct {
			Email string `json:"email"`
			ID string `json:"id,omitempty"`
		}
		if protocol.Decode(input, &req) != nil || !validEmail(req.Email) {
			return protocol.IntegrationResult{}, invalid()
		}
		if req.ID!="" {
			if !open || !validID(req.ID){return protocol.IntegrationResult{},invalid()}
			// A choice must still match the address at the time of opening.
			var id string
			err:=s.db.QueryRowContext(ctx,`SELECT c.id FROM contacts c JOIN contact_channels e ON e.contact=c.id
				WHERE c.id=? AND e.kind='email' AND e.normalized=? LIMIT 1`,req.ID,strings.ToLower(req.Email)).Scan(&id)
			if err!=nil{return protocol.IntegrationResult{},unavailable()}
			return openContact(id),nil
		}
		items, err := s.Recipients(ctx, req.Email, true)
		if !open || err != nil {
			return recipientResult(items, err)
		}
		if len(items) != 1 {
			return protocol.IntegrationResult{}, &protocol.Error{Code: protocol.Unavailable, Message: "contact unavailable"}
		}
		return openContact(items[0].ID), nil
	}
}

func addRecipient(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if protocol.Decode(input, &req) != nil {
		return protocol.IntegrationResult{}, invalid()
	}
	id, err := s.AddSender(ctx, req.Name, req.Email)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	return openContact(id), nil
}

func recipientResult(items []Recipient, err error) (protocol.IntegrationResult, error) {
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	value, err := json.Marshal(items)
	return protocol.IntegrationResult{Value: value}, err
}

func openContact(id string) protocol.IntegrationResult {
	return protocol.IntegrationResult{
		Action: &protocol.Reference{ID: ID + ".open", Args: map[string]string{"resource": id}},
	}
}
