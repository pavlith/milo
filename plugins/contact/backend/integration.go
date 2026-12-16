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
		"directory-search": searchDirectory,
		"directory-open":   openDirectoryContact,
		"knowledge-resolve": resolveKnowledge,
	}
}

type directoryEntry struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

func searchDirectory(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req struct {
		Search string `json:"search"`
		Kind   string `json:"kind"`
	}
	if protocol.Decode(input, &req) != nil || !textOK(req.Search, 192) ||
		(req.Kind != "" && req.Kind != Person && req.Kind != Organization) {
		return protocol.IntegrationResult{}, invalid()
	}
	search := strings.ToLower(strings.TrimSpace(req.Search))
	if search == "" {
		return protocol.IntegrationResult{}, invalid()
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,kind FROM contacts
 WHERE instr(name_key,?)>0 AND (?='' OR kind=?) ORDER BY name_key,id LIMIT ?`, search, req.Kind, req.Kind, pageSize)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	defer rows.Close()
	items := []directoryEntry{}
	for rows.Next() {
		var entry directoryEntry
		if err := rows.Scan(&entry.ID, &entry.Name, &entry.Kind); err != nil {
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

func openDirectoryContact(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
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
		}
		if protocol.Decode(input, &req) != nil || !validEmail(req.Email) {
			return protocol.IntegrationResult{}, invalid()
		}
		items, err := s.Recipients(ctx, req.Email, true)
		if !open || err != nil {
			return recipientResult(items, err)
		}
		if len(items) == 0 {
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
