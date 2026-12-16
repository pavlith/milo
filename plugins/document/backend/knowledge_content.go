package backend

import (
	"context"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// KnowledgeContent explicitly exports only live owned document/block text.
// Reuse the same revision-pinned extraction as local search, without reading
// the FTS index or traversing linked resources.
func (s *Store) KnowledgeContent(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req protocol.ResourceContentRequest
	if protocol.Decode(input, &req) != nil || !req.Valid() || req.Ref.Owner != ID || !local.ValidID(req.Ref.ID) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	result := protocol.ResourceContent{Version: req.Version, Ref: req.Ref, Revision: req.Revision}
	if req.Ref.Type == "document" || req.Ref.Type == "block" {
		raw, err := json.Marshal(protocol.ResourceSearchContentRequest{Ref: req.Ref, Revision: req.Revision})
		if err != nil { return protocol.IntegrationResult{}, err }
		reply, err := s.KnowledgeSearchContent(ctx, raw)
		if err != nil { return protocol.IntegrationResult{}, err }
		var content protocol.ResourceSearchContent
		if protocol.Decode(reply.Value, &content) != nil || content.Ref != req.Ref ||
			content.Revision != req.Revision || !content.Supported {
			return protocol.IntegrationResult{}, local.Invalid()
		}
		var ok bool
		result, ok = protocol.BoundResourceContent(req, content.Text, content.Partial)
		if !ok { return protocol.IntegrationResult{}, local.Invalid() }
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}
