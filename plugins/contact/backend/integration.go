package backend

import (
	"context"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func recipientIntegrations() map[string]func(*Store, context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
	return map[string]func(*Store, context.Context, json.RawMessage) (protocol.IntegrationResult, error){
		"recipient-search": searchRecipients,
		"recipient-find":   emailRecipients(false),
		"recipient-open":   emailRecipients(true),
		"recipient-add":    addRecipient,
	}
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
		return openRecipient(items[0].ID), nil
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
	return openRecipient(id), nil
}

func recipientResult(items []Recipient, err error) (protocol.IntegrationResult, error) {
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	value, err := json.Marshal(items)
	return protocol.IntegrationResult{Value: value}, err
}

func openRecipient(id string) protocol.IntegrationResult {
	return protocol.IntegrationResult{
		Action: &protocol.Reference{ID: ID + ".open", Args: map[string]string{"resource": id}},
	}
}
