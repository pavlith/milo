package protocol

import (
	"encoding/base64"
	"net/http"
	"strings"
)

// Resource media is an explicitly opted-in, UI-only raster preview contract.
const MaxResourceMediaBytes = 1024 * 1024
const MaxResourceMediaChunk = 40 * 1024

type ResourceMediaRequest struct {
	ID       string `json:"id"`
	Revision string `json:"revision"`
	Offset   int    `json:"offset"`
}

func (q ResourceMediaRequest) ValidFor(owner, kind string) bool {
	return (ResourceRef{Owner: owner, Type: kind, ID: q.ID}).Valid() &&
		q.Offset >= 0 && q.Offset < MaxResourceMediaBytes &&
		validProjectionText(q.Revision, MaxResourceRevisionBytes) &&
		(q.Revision == "" && q.Offset == 0 || strings.TrimSpace(q.Revision) != "")
}

type ResourceMediaBlock struct {
	Ref      ResourceRef `json:"ref"`
	Revision string      `json:"revision"`
	MIME     string      `json:"mime"`
	Size     int         `json:"size"`
	Data     string      `json:"data"`
	Next     int         `json:"next"`
}

func RasterMedia(mime string) bool {
	switch mime {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp":
		return true
	default:
		return false
	}
}

func (b ResourceMediaBlock) ValidFor(ref ResourceRef, q ResourceMediaRequest) bool {
	if !q.ValidFor(ref.Owner, ref.Type) || q.ID != ref.ID || b.Ref != ref ||
		strings.TrimSpace(b.Revision) == "" || !validProjectionText(b.Revision, MaxResourceRevisionBytes) ||
		q.Revision != "" && b.Revision != q.Revision ||
		!RasterMedia(b.MIME) || b.Size <= 0 || b.Size > MaxResourceMediaBytes ||
		b.Next <= q.Offset || b.Next > b.Size || len(b.Data) > base64.StdEncoding.EncodedLen(MaxResourceMediaChunk) {
		return false
	}
	data, err := base64.StdEncoding.Strict().DecodeString(b.Data)
	if err != nil || base64.StdEncoding.EncodeToString(data) != b.Data ||
		len(data) != b.Next-q.Offset || len(data) > MaxResourceMediaChunk {
		return false
	}
	return q.Offset != 0 || http.DetectContentType(data) == b.MIME
}
