package backend

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Only task-owned notes are exported. No linked projects or child tasks.
func knowledgeContent(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var q protocol.ResourceContentRequest
	if protocol.Decode(input, &q) != nil || !q.Valid() || q.Ref.Owner != ID || q.Ref.Type != "task" || !local.ValidID(q.Ref.ID) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	task, err := s.Get(ctx, q.Ref.ID)
	if err != nil { return protocol.IntegrationResult{}, err }
	if task == nil || strconv.Itoa(task.Revision) != q.Revision { return protocol.IntegrationResult{}, local.Unavailable() }
	r, ok := protocol.BoundResourceContent(q, task.Notes, false)
	if !ok { return protocol.IntegrationResult{}, local.Invalid() }
	value, err := json.Marshal(r)
	return protocol.IntegrationResult{Value: value}, err
}
