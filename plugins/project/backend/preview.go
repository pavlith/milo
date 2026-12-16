package backend

import (
	"context"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Explicit preview opt-in: never expose notes, labels, project membership or credentials.
func previewTask(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req taskID
	if protocol.Decode(input, &req) != nil || !local.ValidID(req.ID) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	task, err := s.Get(ctx, req.ID)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	if task == nil {
		return protocol.IntegrationResult{Value: json.RawMessage("null")}, nil
	}
	preview := protocol.ResourcePreview{
		Ref: protocol.ResourceRef{Owner: ID, Type: "task", ID: req.ID},
		Fields: []protocol.ResourcePreviewField{},
	}
	add := func(en, ru, value string) {
		if value != "" {
			preview.Fields = append(preview.Fields, protocol.ResourcePreviewField{Label: protocol.ResourcePreviewLabel{EN: en, RU: ru}, Value: value})
		}
	}
	add("Status", "Статус", task.Status)
	add("Priority", "Приоритет", task.Priority)
	add("Due date", "Срок", task.Due)
	value, err := json.Marshal(preview)
	return protocol.IntegrationResult{Value: value}, err
}
