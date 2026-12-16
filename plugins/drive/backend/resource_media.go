package backend

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"mime"
	"net/http"
	"strconv"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Use the owner-scoped local version store, never a remote URL or file path.
func readReferenceMedia(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req protocol.ResourceMediaRequest
	if protocol.Decode(input, &req) != nil || !req.ValidFor(ID, "entry") || !local.ValidID(req.ID) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	entry, err := s.Get(ctx, req.ID)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	revision := strconv.Itoa(entry.Revision)
	media, _, _ := mime.ParseMediaType(entry.MIME)
	if entry.Kind != "file" || entry.Trashed || entry.Version < 1 ||
		entry.Size <= 0 || entry.Size > protocol.MaxResourceMediaBytes || !protocol.RasterMedia(media) ||
		(req.Revision != "" && req.Revision != revision) || req.Offset >= entry.Size {
		return protocol.IntegrationResult{}, local.Unavailable()
	}
	first, err := s.Read(ctx, ReadRequest{ID: entry.ID, Version: entry.Version})
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	header, err := base64.StdEncoding.DecodeString(first.Data)
	if err != nil || http.DetectContentType(header) != media {
		return protocol.IntegrationResult{}, local.Unavailable()
	}
	block := first
	if req.Offset != 0 {
		block, err = s.Read(ctx, ReadRequest{ID: entry.ID, Version: entry.Version, Offset: req.Offset})
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
	}
	current, err := s.Get(ctx, req.ID)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	if current.Revision != entry.Revision || current.Version != entry.Version {
		return protocol.IntegrationResult{}, local.Unavailable()
	}
	result := protocol.ResourceMediaBlock{
		Ref: protocol.ResourceRef{Owner: ID, Type: "entry", ID: entry.ID},
		Revision: revision, MIME: media, Size: entry.Size, Data: block.Data, Next: block.Next,
	}
	if !result.ValidFor(result.Ref, req) {
		return protocol.IntegrationResult{}, local.Unavailable()
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}
