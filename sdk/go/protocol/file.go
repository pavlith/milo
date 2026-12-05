package protocol

import "encoding/json"

// FileSource names owner-scoped data handlers used for an editor export.
// The host supplies the editor resource and a sequential byte offset.
type FileSource struct {
	ID   string `json:"id"`
	Info string `json:"info"`
	Read string `json:"read"`
}

type FileRequest struct {
	Resource string          `json:"resource"`
	Options  json.RawMessage `json:"options"`
	Offset   int             `json:"offset"`
}

type FileInfo struct {
	Name string `json:"name"`
	Size int    `json:"size"`
	MIME string `json:"mime,omitempty"`
}

type FileBlock struct {
	Data string `json:"data"`
	Next int    `json:"next"`
}
