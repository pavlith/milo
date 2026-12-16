package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Drive exports selected local metadata only. An upload's MIME declaration
// does not establish that its contents are safe to project. This operation
// never opens file bytes, contacts a cloud provider, or reads child resources.
func knowledgeContent(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var request protocol.ResourceContentRequest
	if protocol.Decode(input, &request) != nil || !request.Valid() ||
		request.Ref.Owner != ID || request.Ref.Type != "entry" || !local.ValidID(request.Ref.ID) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	entry, err := s.Get(ctx, request.Ref.ID)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	if strconv.Itoa(entry.Revision) != request.Revision {
		return protocol.IntegrationResult{}, local.Unavailable()
	}

	isFile := entry.Kind == "file"
	text := fmt.Sprintf("name: %s\nkind: %s", entry.Name, entry.Kind)
	if isFile {
		text = fmt.Sprintf("body: unsupported\n%s\nsize: %d bytes\nMIME: %s", text, entry.Size, entry.MIME)
	}
	result, ok := protocol.BoundResourceFragment(request, "entry-metadata", text, isFile)
	if !ok {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}
