package backend

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// ResolveKnowledge prepares the host-only document provider. Registration
// belongs to the installable plugin manifest in the next increment.
func (s *Store) ResolveKnowledge(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var ref protocol.ResourceRef
	if protocol.Decode(input, &ref) != nil || !ref.Valid() || ref.Owner != ID ||
		ref.Type != "document" || !local.ValidID(ref.ID) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	item, err := s.Metadata(ctx, ref.ID)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	result := protocol.ResourceLookup{Status: "missing"}
	if item != nil {
		result.Status = "found"
		result.Resource = &protocol.ResourceProjection{
			Ref: ref, Title: item.Title, Revision: strconv.Itoa(item.Revision),
		}
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}
