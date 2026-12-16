package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Drive exports selected local metadata and explicitly approved local text.
// This operation never contacts a cloud provider or reads child resources.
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
	fragmentID, partial := "entry-metadata", isFile
	if isFile {
		text = fmt.Sprintf("%s\nsize: %d bytes\nMIME: %s", text, entry.Size, entry.MIME)
		body, supported, err := s.knowledgeFileText(ctx, entry)
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		if supported {
			fragmentID, partial = "file-text", false
			window, clipped := local.RelevantTextWindow(body, request.Query, request.MaxBytes-len(text)-2)
			partial = clipped
			if window != "" {
				text += "\n\n" + window
			}
		} else {
			text = "body: unsupported\n" + text
		}
	}
	// The version bytes are immutable, but entry visibility and the current
	// revision may change while reading. Recheck even for metadata fallback.
	after, err := s.Get(ctx, request.Ref.ID)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	if after != entry || ctx.Err() != nil {
		return protocol.IntegrationResult{}, local.Unavailable()
	}
	result, ok := protocol.BoundResourceContent(request, fragmentID, text, partial)
	if !ok {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}
