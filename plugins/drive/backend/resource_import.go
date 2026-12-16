package backend

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Host-scoped tokens are not resource IDs. Domain-separated hashes prevent
// the peer from addressing a native upload or selecting an existing entry.
func importID(domain, token string) string {
	sum := sha256.Sum256([]byte(domain + ":" + token))
	return hex.EncodeToString(sum[:16])
}

func importReferenceFile(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req protocol.ResourceFileImportRequest
	if protocol.Decode(input, &req) != nil || !req.Valid() {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	stage, entry := importID("peer-upload", req.Token), importID("peer-entry", req.Token)
	reply := protocol.IntegrationResult{Value: json.RawMessage("null")}
	switch req.Phase {
	case "begin":
		// New files only, local root, no replacement or path supplied by peer.
		return reply, s.beginUpload(ctx, Upload{ID: stage, Entry: entry, Name: req.Name, MIME: req.MIME, Size: req.Size}, true)
	case "write":
		var media string
		if err := s.QueryRowContext(ctx, "SELECT mime FROM uploads WHERE id=? AND entry=? AND revision=0", stage, entry).Scan(&media); err != nil {
			return protocol.IntegrationResult{}, local.Unavailable()
		}
		if req.Offset == 0 && protocol.RasterMedia(media) {
			data, err := base64.StdEncoding.DecodeString(req.Data)
			if err != nil || http.DetectContentType(data) != media {
				return protocol.IntegrationResult{}, local.Invalid()
			}
		}
		return reply, s.WriteBlock(ctx, UploadBlock{ID: stage, Offset: req.Offset, Data: req.Data})
	case "cancel":
		return reply, s.CancelUpload(ctx, EntryID{ID: stage})
	case "finish":
		if err := s.FinishUpload(ctx, EntryID{ID: stage}); err != nil {
			return protocol.IntegrationResult{}, err
		}
		file, err := s.Get(ctx, entry)
		if err != nil { return protocol.IntegrationResult{}, err }
		value, err := json.Marshal(protocol.ResourceFileImportReceipt{
			Ref: protocol.ResourceRef{Owner: ID, Type: "entry", ID: entry}, Name: file.Name,
		})
		return protocol.IntegrationResult{Value: value}, err
	}
	return protocol.IntegrationResult{}, local.Invalid()
}
