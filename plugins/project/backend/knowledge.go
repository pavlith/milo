package backend

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// resolveKnowledge returns only minimal task metadata, never task notes,
// credentials, arbitrary SQL or an editor action.
func resolveKnowledge(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var ref protocol.ResourceRef
	if protocol.Decode(input, &ref) != nil || !ref.Valid() || ref.Owner != ID ||
		ref.Type != "task" || !local.ValidID(ref.ID) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	task, err := s.Get(ctx, ref.ID)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	result := protocol.ResourceLookup{Status: "missing"}
	if task != nil {
		result.Status = "found"
		result.Resource = &protocol.ResourceProjection{
			Ref: ref, Title: task.Title, Revision: strconv.Itoa(task.Revision),
		}
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}
