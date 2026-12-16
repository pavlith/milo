package backend

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Transport envelope matches the shared editor. This is not a renderer's
// ProseMirror schema: unknown extension types and attributes are preserved.
const MaxContentBytes = 1 << 20
const maxDepth = 64
const maxValues = 50000

var typeName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,95}$`)

func decodeValue(d *json.Decoder, depth int, count *int) (any, error) {
	*count = *count + 1
	if depth > maxDepth || *count > maxValues {
		return nil, local.Invalid()
	}
	token, err := d.Token()
	if err != nil {
		return nil, local.Invalid()
	}
	switch token {
	case json.Delim('{'):
		object := make(map[string]any)
		for d.More() {
			key, err := d.Token()
			name, ok := key.(string)
			if err != nil || !ok || name == "__proto__" || name == "constructor" || name == "prototype" {
				return nil, local.Invalid()
			}
			if _, exists := object[name]; exists {
				return nil, local.Invalid()
			}
			value, err := decodeValue(d, depth+1, count)
			if err != nil {
				return nil, err
			}
			object[name] = value
		}
		end, err := d.Token()
		if err != nil || end != json.Delim('}') {
			return nil, local.Invalid()
		}
		return object, nil
	case json.Delim('['):
		items := []any{}
		for d.More() {
			value, err := decodeValue(d, depth+1, count)
			if err != nil {
				return nil, err
			}
			items = append(items, value)
		}
		end, err := d.Token()
		if err != nil || end != json.Delim(']') {
			return nil, local.Invalid()
		}
		return items, nil
	default:
		if _, ok := token.(json.Delim); ok {
			return nil, local.Invalid()
		}
		if n, ok := token.(json.Number); ok {
			if _, err := strconv.ParseFloat(string(n), 64); err != nil {
				return nil, local.Invalid()
			}
		}
		return token, nil
	}
}

func only(object map[string]any, keys ...string) bool {
	for key := range object {
		found := false
		for _, allowed := range keys {
			if key == allowed {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func attributes(object map[string]any) (map[string]any, bool) {
	raw, exists := object["attrs"]
	if !exists {
		return nil, true
	}
	attrs, ok := raw.(map[string]any)
	return attrs, ok
}

func contentInteger(value any, min, max float64) bool {
	number, ok := value.(json.Number)
	if !ok {
		return false
	}
	n, err := number.Float64()
	return err == nil && n >= min && n <= max && math.Trunc(n) == n
}

func validTableCell(attrs map[string]any) bool {
	if !only(attrs, "align", "colspan", "rowspan", "colwidth") {
		return false
	}
	if align := attrs["align"]; align != nil && align != "left" && align != "center" && align != "right" {
		return false
	}
	for _, key := range []string{"colspan", "rowspan"} {
		if value, exists := attrs[key]; exists && !contentInteger(value, 1, 64) {
			return false
		}
	}
	if raw := attrs["colwidth"]; raw != nil {
		widths, ok := raw.([]any)
		if !ok || len(widths) > 64 {
			return false
		}
		for _, width := range widths {
			if !contentInteger(width, 0, 10000) {
				return false
			}
		}
	}
	return true
}

func validEditorColor(value any) bool {
	color, ok := value.(string)
	return ok && (color == "blue" || color == "green" || color == "amber" || color == "red")
}

func validWorkspaceBlock(kind string) bool {
	switch kind {
	case "paragraph", "heading", "blockquote", "bulletList", "orderedList", "codeBlock", "horizontalRule", "table", "collectionEmbed", "callout", "taskList", "columnLayout", "details", "resourceAttachment", "bookmark", "tableOfContents", "blockMath":
		return true
	default:
		return false
	}
}

func validMathContent(kind string, node, attrs map[string]any) bool {
	if kind == "blockMath" {
		if !only(attrs, "blockId", "latex") { return false }
	} else if !only(attrs, "latex") { return false }
	if hasNodeKey(node, "content") || hasNodeKey(node, "marks") { return false }
	latex, ok := attrs["latex"].(string)
	return ok && utf8.ValidString(latex) && strings.TrimSpace(latex) != "" &&
		len(utf16.Encode([]rune(latex))) <= 512 && strings.IndexFunc(latex, unicode.IsControl) < 0
}

func validTaskContent(kind string, node, attrs map[string]any) bool {
	if _, marked := node["marks"]; marked {
		return false
	}
	if kind == "taskList" {
		if !only(attrs, "blockId") {
			return false
		}
	} else {
		if !only(attrs, "blockId", "checked") {
			return false
		}
		if checked, present := attrs["checked"]; present {
			if _, ok := checked.(bool); !ok {
				return false
			}
		}
	}
	children, ok := node["content"].([]any)
	if !ok || len(children) == 0 {
		return false
	}
	for index, child := range children {
		block, _ := child.(map[string]any)
		childKind, _ := block["type"].(string)
		if kind == "taskList" && childKind != "taskItem" ||
			kind == "taskItem" && (index == 0 && childKind != "paragraph" || !validWorkspaceBlock(childKind)) {
			return false
		}
	}
	return true
}

// Attachments contain exactly one existing reference atom. They must not
// introduce a second resource address, executable content or file payload.
func validResourceAttachment(node, attrs map[string]any) bool {
	if !only(attrs, "blockId", "width", "align", "caption") {
		return false
	}
	if width, exists := attrs["width"]; exists && !contentInteger(width, 25, 100) {
		return false
	}
	if raw, exists := attrs["align"]; exists {
		align, ok := raw.(string)
		if !ok || (align != "left" && align != "center" && align != "right") {
			return false
		}
	}
	if raw, exists := attrs["caption"]; exists {
		caption, ok := raw.(string)
		if !ok || !utf8.ValidString(caption) || len(utf16.Encode([]rune(caption))) > 512 || strings.IndexFunc(caption, unicode.IsControl) >= 0 {
			return false
		}
	}
	if _, marked := node["marks"]; marked {
		return false
	}
	children, ok := node["content"].([]any)
	if !ok || len(children) != 1 {
		return false
	}
	child, ok := children[0].(map[string]any)
	if !ok || child["type"] != "resourceReference" {
		return false
	}
	childAttrs, ok := attributes(child)
	if !ok || !only(childAttrs, "uri", "label") {
		return false
	}
	_, marked := child["marks"]
	return !marked
}

var bookmarkURL = regexp.MustCompile("^https?://([a-zA-Z0-9.-]+)(:([0-9]{1,5}))?([/?#].*)?$")
var bookmarkHostLabel = regexp.MustCompile("^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$")

func validBookmark(node, attrs map[string]any) bool {
	if !only(attrs, "blockId", "url", "title", "description", "siteName") {
		return false
	}
	if _, ok := node["marks"]; ok {
		return false
	}
	if _, ok := node["content"]; ok {
		return false
	}
	raw, ok := attrs["url"].(string)
	if !ok || len(raw) > 2048 {
		return false
	}
	for i, r := range raw {
		if r < 33 || r > 126 || r == 96 || strings.ContainsRune("\\<>\"", r) {
			return false
		}
		if r == '%' {
			if i+2 >= len(raw) {
				return false
			}
			for _, c := range raw[i+1 : i+3] {
				if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
					return false
				}
			}
		}
	}
	m := bookmarkURL.FindStringSubmatch(raw)
	if m == nil || len(m[1]) > 253 {
		return false
	}
	for _, label := range strings.Split(m[1], ".") {
		if !bookmarkHostLabel.MatchString(label) {
			return false
		}
	}
	if m[3] != "" {
		port, err := strconv.Atoi(m[3])
		if err != nil || port < 1 || port > 65535 {
			return false
		}
	}
	for key, limit := range map[string]int{"title": 256, "description": 1024, "siteName": 128} {
		if _, present := attrs[key]; key == "siteName" && !present {
			continue
		}
		value, ok := attrs[key].(string)
		if !ok || !utf8.ValidString(value) || len(utf16.Encode([]rune(value))) > limit || strings.IndexFunc(value, unicode.IsControl) >= 0 {
			return false
		}
	}
	return true
}

func validDetailsNode(kind, parent string, node, attrs map[string]any) bool {
	if _, marked := node["marks"]; marked {
		return false
	}
	children, _ := node["content"].([]any)
	switch kind {
	case "details":
		if !only(attrs, "blockId") || len(children) != 2 {
			return false
		}
		summary, _ := children[0].(map[string]any)
		body, _ := children[1].(map[string]any)
		return summary["type"] == "detailsSummary" && body["type"] == "detailsContent"
	case "detailsSummary", "detailsContent":
		if parent != "details" || len(attrs) != 0 || (kind == "detailsContent" && len(children) == 0) {
			return false
		}
		for _, child := range children {
			block, _ := child.(map[string]any)
			childKind, _ := block["type"].(string)
			if kind == "detailsSummary" && childKind != "text" || kind == "detailsContent" && !validWorkspaceBlock(childKind) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func hasNodeKey(node map[string]any, key string) bool { _, exists := node[key]; return exists }

func validateNode(value any, parent string, ids map[string]bool) error {
	root := parent == ""
	node, ok := value.(map[string]any)
	if !ok || !only(node, "type", "attrs", "content", "marks", "text") {
		return local.Invalid()
	}
	kind, ok := node["type"].(string)
	if !ok || !typeName.MatchString(kind) || (kind == "doc") != root {
		return local.Invalid()
	}
	attrs, ok := attributes(node)
	if !ok {
		return local.Invalid()
	}
	if raw := attrs["blockId"]; raw != nil {
		id, ok := raw.(string)
		if !ok || !local.ValidID(id) || ids[id] || !addressableBlock(kind) {
			return local.Invalid()
		}
		ids[id] = true
	}
	if background := attrs["background"]; background != nil {
		if (kind != "paragraph" && kind != "heading" && kind != "codeBlock") || !validEditorColor(background) {
			return local.Invalid()
		}
	}
	if (kind == "tableCell" || kind == "tableHeader") && !validTableCell(attrs) {
		return local.Invalid()
	}
	if (kind == "taskItem" || kind == "taskList") && !validTaskContent(kind, node, attrs) {
		return local.Invalid()
	}
	if kind == "inlineMath" && parent != "paragraph" && parent != "heading" {
		return local.Invalid()
	}
	if (kind == "inlineMath" || kind == "blockMath") && !validMathContent(kind, node, attrs) {
		return local.Invalid()
	}
	if kind == "tableOfContents" && (!only(attrs, "blockId") || hasNodeKey(node, "content") || hasNodeKey(node, "marks")) {
		return local.Invalid()
	}
	if kind == "bookmark" && !validBookmark(node, attrs) {
		return local.Invalid()
	}
	if kind == "resourceAttachment" && !validResourceAttachment(node, attrs) {
		return local.Invalid()
	}
	if (kind == "details" || kind == "detailsSummary" || kind == "detailsContent") && !validDetailsNode(kind, parent, node, attrs) {
		return local.Invalid()
	}
	if kind == "columnLayout" || kind == "column" {
		if !only(attrs, "blockId") {
			return local.Invalid()
		}
		if _, marked := node["marks"]; marked {
			return local.Invalid()
		}
		children, ok := node["content"].([]any)
		if !ok || len(children) == 0 {
			return local.Invalid()
		}
		if kind == "column" && parent != "columnLayout" || kind == "columnLayout" && (len(children) < 2 || len(children) > 4) {
			return local.Invalid()
		}
		for _, child := range children {
			block, _ := child.(map[string]any)
			childKind, _ := block["type"].(string)
			if kind == "columnLayout" && childKind != "column" || kind == "column" && !validWorkspaceBlock(childKind) {
				return local.Invalid()
			}
		}
	}
	if kind == "horizontalRule" || kind == "callout" {
		if !only(attrs, "blockId") {
			return local.Invalid()
		}
		if _, marked := node["marks"]; marked {
			return local.Invalid()
		}
		raw, hasContent := node["content"]
		if kind == "horizontalRule" && hasContent {
			return local.Invalid()
		}
		if kind == "callout" {
			children, ok := raw.([]any)
			if !ok || len(children) == 0 {
				return local.Invalid()
			}
			for _, child := range children {
				block, _ := child.(map[string]any)
				childKind, _ := block["type"].(string)
				if !validWorkspaceBlock(childKind) {
					return local.Invalid()
				}
			}
		}
	}
	if kind == "collectionEmbed" {
		collectionID, ok := attrs["collectionId"].(string)
		if !ok || !local.ValidID(collectionID) || !only(attrs, "collectionId", "viewId", "blockId") {
			return local.Invalid()
		}
		if raw := attrs["viewId"]; raw != nil {
			viewID, ok := raw.(string)
			if !ok || !local.ValidID(viewID) {
				return local.Invalid()
			}
		}
		if _, exists := node["content"]; exists {
			return local.Invalid()
		}
		if _, exists := node["marks"]; exists {
			return local.Invalid()
		}
	}
	if kind == "resourceReference" {
		uri, uriOK := attrs["uri"].(string)
		label, labelOK := attrs["label"].(string)
		if _, err := protocol.ParseResourceRef(uri); !uriOK || err != nil || !labelOK ||
			label == "" || !utf8.ValidString(label) || len(utf16.Encode([]rune(label))) > 256 ||
			strings.TrimSpace(label) != label {
			return local.Invalid()
		}
		for _, r := range label {
			if unicode.IsControl(r) {
				return local.Invalid()
			}
		}
		if _, exists := node["content"]; exists {
			return local.Invalid()
		}
	}
	if raw, exists := node["marks"]; exists {
		marks, ok := raw.([]any)
		if !ok || root {
			return local.Invalid()
		}
		for _, item := range marks {
			mark, ok := item.(map[string]any)
			if !ok || !only(mark, "type", "attrs") {
				return local.Invalid()
			}
			name, ok := mark["type"].(string)
			if !ok || !typeName.MatchString(name) {
				return local.Invalid()
			}
			markAttrs, ok := attributes(mark)
			if !ok || (name == "textColor" || name == "highlight") && (!only(markAttrs, "color") || !validEditorColor(markAttrs["color"])) {
				return local.Invalid()
			}
		}
	}
	if kind == "text" {
		text, ok := node["text"].(string)
		if !ok || text == "" {
			return local.Invalid()
		}
		if _, exists := node["content"]; exists {
			return local.Invalid()
		}
	} else if _, exists := node["text"]; exists {
		return local.Invalid()
	}
	if raw, exists := node["content"]; exists {
		children, ok := raw.([]any)
		if !ok {
			return local.Invalid()
		}
		for _, child := range children {
			if err := validateNode(child, kind, ids); err != nil {
				return err
			}
		}
	}
	return nil
}

// ValidateContent checks bounded JSON, exact envelope, block identity
// and reference syntax. A reference is never an authorization grant.
func ValidateContent(raw json.RawMessage) error {
	_, err := validatedContent(raw)
	return err
}

func validatedContent(raw json.RawMessage) (map[string]any, error) {
	if len(raw) == 0 || len(raw) > MaxContentBytes || !utf8.Valid(raw) {
		return nil, local.Invalid()
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	count := 0
	value, err := decodeValue(decoder, 0, &count)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, local.Invalid()
	}
	envelope, ok := value.(map[string]any)
	if !ok || !only(envelope, "version", "content") {
		return nil, local.Invalid()
	}
	version, ok := envelope["version"].(json.Number)
	if !ok || version != "1" {
		return nil, local.Invalid()
	}
	if err := validateNode(envelope["content"], "", make(map[string]bool)); err != nil {
		return nil, err
	}
	return envelope, nil
}
