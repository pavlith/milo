package backend

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const maxCellTextBytes = 2048
const maxCellJSONBytes = 8192
const maxCellNumber = 9007199254740991

// CellChange is a sparse patch keyed by stable property ID. A JSON null
// clears a cell; an omitted property is not changed. Missing Value is invalid.
type CellChange struct {
	PropertyID string          `json:"propertyId"`
	Value      json.RawMessage `json:"value"`
}

// Go's JSON decoder replaces unpaired UTF-16 escapes. Reject them before
// decoding so stored strings never differ silently from the TS contract.
// The caller has already checked json.Valid.
func validCellStringEscapes(raw []byte) bool {
	for i := 1; i < len(raw)-1; i++ {
		if raw[i] != '\\' {
			continue
		}
		i++
		if raw[i] != 'u' {
			continue
		}
		code, err := strconv.ParseUint(string(raw[i+1:i+5]), 16, 16)
		if err != nil {
			return false
		}
		i += 4
		if code >= 0xDC00 && code <= 0xDFFF {
			return false
		}
		if code >= 0xD800 && code <= 0xDBFF {
			if i+6 >= len(raw)-1 || raw[i+1] != '\\' || raw[i+2] != 'u' {
				return false
			}
			low, err := strconv.ParseUint(string(raw[i+3:i+7]), 16, 16)
			if err != nil || low < 0xDC00 || low > 0xDFFF {
				return false
			}
			i += 6
		}
	}
	return true
}

// NormalizeCellValue validates the scalar according to a live property kind.
// No coercion, locale-dependent number/date parsing or resource resolution
// takes place here. JSON output is normalized by Go, not a byte-level
// cross-language canonicalization/signature format.
func NormalizeCellValue(kind string, raw json.RawMessage) (json.RawMessage, error) {
	if !validPropertyKind(kind) || len(raw) == 0 || len(raw) > maxCellJSONBytes ||
		!utf8.Valid(raw) || !json.Valid(raw) {
		return nil, local.Invalid()
	}
	value := bytes.TrimSpace(raw)
	if bytes.Equal(value, []byte("null")) {
		return json.RawMessage("null"), nil
	}
	switch kind {
	case "text", "date", "reference":
		if value[0] != '"' || !validCellStringEscapes(value) {
			return nil, local.Invalid()
		}
		var text string
		if json.Unmarshal(value, &text) != nil {
			return nil, local.Invalid()
		}
		switch kind {
		case "text":
			if !local.TextOK(text, maxCellTextBytes) {
				return nil, local.Invalid()
			}
		case "date":
			parsed, err := time.Parse("2006-01-02", text)
			if err != nil || parsed.Year() < 1 || parsed.Year() > 9999 || parsed.Format("2006-01-02") != text {
				return nil, local.Invalid()
			}
		case "reference":
			if _, err := protocol.ParseResourceRef(text); err != nil {
				return nil, local.Invalid()
			}
		}
		// Avoid HTML escaping expanding an otherwise valid 2 KiB string
		// beyond the raw scalar limit on the next read.
		var encoded bytes.Buffer
		encoder := json.NewEncoder(&encoded)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(text); err != nil {
			return nil, err
		}
		return json.RawMessage(bytes.TrimSpace(encoded.Bytes())), nil
	case "number":
		var number float64
		if json.Unmarshal(value, &number) != nil || math.IsNaN(number) || math.IsInf(number, 0) ||
			math.Abs(number) > maxCellNumber {
			return nil, local.Invalid()
		}
		if number == 0 {
			number = 0 // normalize negative zero
		}
		return json.Marshal(number)
	case "checkbox":
		var checked bool
		if json.Unmarshal(value, &checked) != nil {
			return nil, local.Invalid()
		}
		return json.Marshal(checked)
	}
	return nil, local.Invalid()
}

// NormalizeCellChanges is deliberately storage-independent. D03c must
// read the active property schema within the same CAS write transaction,
// then call this before writing any cells. No partial patch is returned.
func NormalizeCellChanges(properties []CollectionProperty, changes []CellChange) ([]CellChange, error) {
	if len(properties) > maxCollectionProperties || len(changes) == 0 || len(changes) > maxCollectionProperties {
		return nil, local.Invalid()
	}
	kinds := make(map[string]string, len(properties))
	for _, property := range properties {
		if !local.ValidID(property.ID) || !validPropertyKind(property.Kind) || kinds[property.ID] != "" {
			return nil, local.Invalid()
		}
		kinds[property.ID] = property.Kind
	}
	seen := map[string]bool{}
	result := make([]CellChange, 0, len(changes))
	for _, change := range changes {
		if seen[change.PropertyID] || kinds[change.PropertyID] == "" {
			return nil, local.Invalid()
		}
		value, err := NormalizeCellValue(kinds[change.PropertyID], change.Value)
		if err != nil {
			return nil, err
		}
		seen[change.PropertyID] = true
		result = append(result, CellChange{PropertyID: change.PropertyID, Value: value})
	}
	return result, nil
}
