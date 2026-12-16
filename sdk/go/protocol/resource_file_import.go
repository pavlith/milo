package protocol

import (
	"encoding/base64"
	"regexp"
	"strings"
	"unicode"
)

const MaxResourceImportBytes = 1024 * 1024
const ResourceImportChunkBytes = 4096

var importToken = regexp.MustCompile(`^[0-9a-f]{32}$`)

type ResourceFileImportRequest struct {
	Phase string `json:"phase"`
	Token string `json:"token"`
	Kind string `json:"kind,omitempty"`
	Name string `json:"name,omitempty"`
	MIME string `json:"mime,omitempty"`
	Size int `json:"size,omitempty"`
	Offset int `json:"offset,omitempty"`
	Data string `json:"data,omitempty"`
}

func validImportName(name string) bool {
	return name != "" && name != "." && name != ".." && strings.TrimSpace(name) == name &&
		validProjectionText(name, 240) && !strings.ContainsAny(name, "/\\:") && strings.IndexFunc(name, unicode.IsControl) < 0
}

func (q ResourceFileImportRequest) Valid() bool {
	if !importToken.MatchString(q.Token) { return false }
	switch q.Phase {
	case "begin":
		return (q.Kind == "file" || q.Kind == "image") && validImportName(q.Name) &&
			q.MIME != "" && validProjectionText(q.MIME, 160) && strings.IndexFunc(q.MIME, unicode.IsControl) < 0 &&
			q.Size >= 0 && q.Size <= MaxResourceImportBytes && q.Offset == 0 && q.Data == "" &&
			(q.Kind != "image" || q.Size > 0 && RasterMedia(q.MIME))
	case "write":
		if q.Kind != "" || q.Name != "" || q.MIME != "" || q.Size != 0 ||
			q.Offset < 0 || q.Offset >= MaxResourceImportBytes || q.Offset%ResourceImportChunkBytes != 0 ||
			len(q.Data) > base64.StdEncoding.EncodedLen(ResourceImportChunkBytes) { return false }
		bytes, err := base64.StdEncoding.Strict().DecodeString(q.Data)
		return err == nil && len(bytes) > 0 && len(bytes) <= ResourceImportChunkBytes &&
			q.Offset+len(bytes) <= MaxResourceImportBytes && base64.StdEncoding.EncodeToString(bytes) == q.Data
	case "finish", "cancel":
		return q.Kind == "" && q.Name == "" && q.MIME == "" && q.Size == 0 && q.Offset == 0 && q.Data == ""
	default:
		return false
	}
}

type ResourceFileImportReceipt struct {
	Ref ResourceRef `json:"ref"`
	Name string `json:"name"`
}

func (r ResourceFileImportReceipt) ValidFor(owner, kind string) bool {
	return r.Ref.Valid() && r.Ref.Owner == owner && r.Ref.Type == kind && validImportName(r.Name)
}
