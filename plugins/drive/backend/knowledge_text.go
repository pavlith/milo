package backend

import (
	"context"
	"encoding/base64"
	"encoding/xml"
	"io"
	"mime"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/local"
)

// Read only small, already local immutable file versions. The request's
// excerpt budget is enforced separately by the ResourceContent contract.
const maxKnowledgeTextFileBytes = 256 * 1024

func knowledgeTextMedia(value string) string {
	media, _, err := mime.ParseMediaType(value)
	if err != nil {
		return ""
	}
	switch media {
	case "text/html", "application/xhtml+xml":
		return "html"
	case "text/plain", "text/markdown", "text/x-markdown", "text/csv", "text/tab-separated-values",
		"text/xml", "application/xml", "application/json", "text/json",
		"text/css", "text/javascript", "application/javascript", "application/ecmascript",
		"text/typescript", "application/typescript", "text/x-go", "text/x-python",
		"text/x-java", "text/x-java-source", "text/x-c", "text/x-c++", "text/x-csrc",
		"text/x-chdr", "text/x-c++src", "text/x-rust", "text/x-shellscript",
		"application/x-sh", "text/x-sql", "application/sql", "text/yaml", "application/yaml",
		"text/x-yaml", "text/x-ruby", "text/x-php", "text/x-lua", "text/x-toml":
		return "text"
	}
	return ""
}

func (s *Store) knowledgeFileText(ctx context.Context, entry Entry) (string, bool, error) {
	media := knowledgeTextMedia(entry.MIME)
	if entry.Kind != "file" || entry.Trashed || entry.Version < 1 || media == "" ||
		entry.Size < 0 || entry.Size > maxKnowledgeTextFileBytes {
		return "", false, nil
	}
	data := make([]byte, 0, entry.Size)
	for len(data) < entry.Size {
		if err := ctx.Err(); err != nil {
			return "", false, err
		}
		block, err := s.Read(ctx, ReadRequest{ID: entry.ID, Version: entry.Version, Offset: len(data)})
		if err != nil {
			return "", false, err
		}
		bytes, err := base64.StdEncoding.DecodeString(block.Data)
		if err != nil || len(bytes) == 0 || block.Next != len(data)+len(bytes) || block.Next > entry.Size {
			return "", false, local.Unavailable()
		}
		data = append(data, bytes...)
	}
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	value, ok := decodeKnowledgeText(data, media)
	return value, ok, nil
}

// MIME alone is not proof of text. Accept UTF-8 only; reject binary/control
// data rather than guessing an encoding. HTML is parsed, not rendered.
func decodeKnowledgeText(data []byte, media string) (string, bool) {
	if !utf8.Valid(data) || len(data) > maxKnowledgeTextFileBytes {
		return "", false
	}
	value := strings.TrimPrefix(string(data), "\ufeff")
	value = strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\r", "\n")
	if !knowledgePlainText(value) {
		return "", false
	}
	switch media {
	case "text":
		return value, true
	case "html":
		return extractKnowledgeHTML(value)
	}
	return "", false
}

func knowledgePlainText(value string) bool {
	return strings.IndexFunc(value, func(r rune) bool {
		return unicode.IsControl(r) && r != '\n' && r != '\t'
	}) < 0
}

// The standard-library tokenizer handles well-formed and simple HTML.
// Unsupported/malformed markup fails closed; no script, attributes,
// external entities, network access or browser execution participate.
func extractKnowledgeHTML(value string) (string, bool) {
	decoder := xml.NewDecoder(strings.NewReader(value))
	decoder.Strict = false
	decoder.AutoClose = xml.HTMLAutoClose
	decoder.Entity = xml.HTMLEntity
	var out strings.Builder
	depth, hidden := 0, 0
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", false
		}
		switch t := token.(type) {
		case xml.StartElement:
			depth++
			if hidden == 0 {
				switch strings.ToLower(t.Name.Local) {
				case "script", "style", "template", "noscript", "head":
					hidden = depth
				case "p", "br", "div", "li", "h1", "h2", "h3", "h4", "h5", "h6", "tr":
					out.WriteByte('\n')
				}
			}
		case xml.EndElement:
			if hidden == depth {
				hidden = 0
			}
			depth--
		case xml.CharData:
			if hidden == 0 {
				out.Write([]byte(t))
			}
		}
		if depth < 0 || depth > 128 || out.Len() > maxKnowledgeTextFileBytes {
			return "", false
		}
	}
	text := strings.TrimSpace(out.String())
	if depth != 0 || hidden != 0 || !knowledgePlainText(text) {
		return "", false
	}
	return text, true
}
