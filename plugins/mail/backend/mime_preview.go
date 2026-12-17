package backend

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"unicode"

	"github.com/emersion/go-message"
	_ "github.com/emersion/go-message/charset"
)

const (
	maxMessageBytes = 32 << 10
	maxTextBytes = 8 << 10
	maxHTMLBytes = 24 << 10
	maxMIMEDepth = 16
	maxMIMEParts = 128
	maxMessageIdentifiers = 32
)

type mimePreview struct {
	Text string
	HTML string // untrusted, never rendered or indexed
	References []string
	Partial bool
	Malformed bool
}

type mimeWalkBudget struct {
	parts int
	textFound, htmlFound bool
}

// This parser consumes only the existing bounded RFC822 preview, never a
// full attachment. go-message handles transfer decoding and declared charset
// conversion exactly once. Unknown or ambiguous encodings are not rendered.
func parseMIMEPreview(input io.Reader) mimePreview {
	return parseMIMEContent(input, maxMessageBytes)
}

func parseMIMEContent(input io.Reader, limit int) mimePreview {
	var result mimePreview
	raw, err := io.ReadAll(io.LimitReader(input, int64(limit+1)))
	result.Partial = err != nil || len(raw) >= limit
	if len(raw) > limit {
		raw = raw[:limit]
	}
	entity, err := message.Read(bytes.NewReader(raw))
	if err != nil || entity == nil {
		result.Malformed = true
		return result
	}
	result.References = boundedMessageIdentifiers(strings.Fields(entity.Header.Get("References")))
	var budget mimeWalkBudget
	readMIMEEntity(entity, &result, &budget, maxMIMEDepth)
	return result
}

func readMIMEEntity(entity *message.Entity, result *mimePreview, budget *mimeWalkBudget, depth int) {
	if depth == 0 || budget.parts >= maxMIMEParts {
		result.Partial = true
		return
	}
	budget.parts++
	for _, header := range []string{"Content-Type", "Content-Disposition", "Content-Transfer-Encoding", "Content-ID"} {
		if len(entity.Header.Values(header)) > 1 {
			result.Malformed = true
			return
		}
	}
	mediaType, params, err := entity.Header.ContentType()
	disposition, dispParams, dispErr := entity.Header.ContentDisposition()
	if err != nil || (dispErr != nil && entity.Header.Has("Content-Disposition")) {
		result.Malformed = true
		return
	}
	if strings.EqualFold(disposition, "attachment") || params["name"] != "" || dispParams["filename"] != "" {
		return
	}
	switch strings.ToLower(mediaType) {
	case "text/plain", "text/html":
		isHTML := strings.EqualFold(mediaType, "text/html")
		if (isHTML && budget.htmlFound) || (!isHTML && budget.textFound) {
			return
		}
		limit := maxTextBytes
		if isHTML {
			limit = maxHTMLBytes
		}
		body, err := io.ReadAll(io.LimitReader(entity.Body, int64(limit+1)))
		if err != nil || len(body) > limit {
			result.Partial = true
		}
		value := boundedUTF8(string(body), limit)
		if isHTML {
			result.HTML, budget.htmlFound = value, true
		} else {
			result.Text, budget.textFound = value, true
		}
		return
	case "multipart/digest", "multipart/encrypted":
		// Embedded messages and encrypted payloads are not the outer body.
		return
	}
	parts := entity.MultipartReader()
	if parts == nil {
		return
	}
	defer parts.Close()
	related := strings.EqualFold(mediaType, "multipart/related")
	signed := strings.EqualFold(mediaType, "multipart/signed")
	root := strings.Trim(strings.TrimSpace(params["start"]), "<>")
	for i := 0; budget.parts < maxMIMEParts && i < maxMIMEParts; i++ {
		part, err := parts.NextPart()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				result.Partial = true
				result.Malformed = true
			}
			return
		}
		if part == nil {
			result.Malformed = true
			return
		}
		// Related siblings are resources, not alternate message bodies.
		// Signed content is not verified here; only inspect its first part.
		if related {
			cid := strings.Trim(strings.TrimSpace(part.Header.Get("Content-ID")), "<>")
			if (root == "" && i == 0) || (root != "" && cid == root) {
				readMIMEEntity(part, result, budget, depth-1)
				return
			}
			continue
		}
		readMIMEEntity(part, result, budget, depth-1)
		if signed || (budget.textFound && budget.htmlFound) {
			return
		}
	}
	result.Partial = true
}

// Message-ID fields are untrusted threading hints, not local resource IDs.
func cleanMessageIdentifier(value string) string {
	value = strings.Trim(strings.TrimSpace(value), "<>")
	if value == "" || len(value) > 512 || strings.ContainsAny(value, "<>") ||
		strings.ContainsFunc(value, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return ""
	}
	return value
}

func boundedMessageIdentifiers(values []string) []string {
	var result []string
	seen := make(map[string]bool)
	for _, value := range values {
		id := cleanMessageIdentifier(value)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		result = append(result, id)
		if len(result) == maxMessageIdentifiers {
			break
		}
	}
	return result
}
