package backend

import (
	"path"
	"strconv"
	"strings"

	"github.com/emersion/go-imap/v2"
)

type mimePart struct {
	Section string `json:"section"`
	MediaType string `json:"mediaType"`
	Disposition string `json:"disposition,omitempty"`
	Filename string `json:"filename,omitempty"`
	ContentID string `json:"contentId,omitempty"`
	Encoding string `json:"encoding,omitempty"`
	Charset string `json:"charset,omitempty"`
	EncodedSize uint32 `json:"encodedSize"`
	HasEncodedSize bool `json:"hasEncodedSize"`
	Attachment bool `json:"attachment"`
	Inline bool `json:"inline"`
}

// BODYSTRUCTURE supplies metadata even when the preview ends before the
// attachment header. Use the actual IMAP section path, not a filename or
// a parser traversal index, for future on-demand retrieval.
func describeMIMEParts(structure imap.BodyStructure) ([]mimePart, bool) {
	var result []mimePart
	truncated := false
	visited := 0
	var walk func(imap.BodyStructure, string, int)
	walk = func(node imap.BodyStructure, section string, depth int) {
		if node == nil {
			return
		}
		if depth == 0 || visited >= maxMIMEParts {
			truncated = true
			return
		}
		visited++
		part := mimePart{Section: section, MediaType: mailHeader(node.MediaType())}
		disposition := node.Disposition()
		if disposition != nil {
			part.Disposition = mailHeader(strings.ToLower(disposition.Value))
			part.Filename = safeMIMEFilename(disposition.Params["filename"])
		}
		switch bs := node.(type) {
		case *imap.BodyStructureSinglePart:
			if section == "" {
				part.Section = "1"
			}
			part.Filename = safeMIMEFilename(bs.Filename())
			part.ContentID = cleanMessageIdentifier(bs.ID)
			part.Encoding = mailHeader(strings.ToLower(bs.Encoding))
			part.Charset = mailHeader(bs.Params["charset"])
			part.EncodedSize, part.HasEncodedSize = bs.Size, true
			part.Inline = part.Disposition == "inline" || part.ContentID != ""
			part.Attachment = part.Disposition == "attachment" || part.Filename != "" ||
				(part.MediaType != "text/plain" && part.MediaType != "text/html" &&
				part.MediaType != "application/pgp-signature" && part.MediaType != "application/pkcs7-signature" &&
				part.MediaType != "application/x-pkcs7-signature")
			result = append(result, part)
		case *imap.BodyStructureMultiPart:
			if part.Disposition == "attachment" || part.Filename != "" {
				part.Attachment = true
				result = append(result, part)
				return
			}
			for i, child := range bs.Children {
				if visited >= maxMIMEParts {
					truncated = true
					break
				}
				childSection := strconv.Itoa(i+1)
				if section != "" {
					childSection = section + "." + childSection
				}
				walk(child, childSection, depth-1)
			}
		}
	}
	walk(structure, "", maxMIMEDepth)
	return result, truncated
}

func safeMIMEFilename(value string) string {
	if value == "" {
		return ""
	}
	value = path.Base(strings.ReplaceAll(value, "\\", "/"))
	if value == "." || value == ".." || value == "/" {
		return ""
	}
	return mailHeader(value)
}
