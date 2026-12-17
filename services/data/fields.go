package data

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const (
	MaxValueBytes = 65536
	MaxOptions    = 128
)

type FieldType = dataapi.FieldType

// One registry controls both schema validation and physical storage.
var fieldTypes = []FieldType{
	{Kind: FieldInteger, SQLite: "INTEGER"}, {Kind: FieldDuration, SQLite: "INTEGER"}, {Kind: FieldURL, SQLite: "TEXT"}, {Kind: FieldMultiReference, SQLite: "TEXT"},
	{Kind: FieldText, SQLite: "TEXT", Options: false}, {Kind: FieldNumber, SQLite: "REAL", Options: false},
	{Kind: FieldCheckbox, SQLite: "INTEGER", Options: false}, {Kind: FieldDate, SQLite: "TEXT", Options: false},
	{Kind: FieldReference, SQLite: "TEXT", Options: false}, {Kind: FieldLongText, SQLite: "TEXT", Options: false},
	{Kind: FieldDateTime, SQLite: "TEXT", Options: false}, {Kind: FieldEmail, SQLite: "TEXT", Options: false},
	{Kind: FieldPhone, SQLite: "TEXT", Options: false}, {Kind: FieldSelect, SQLite: "TEXT", Options: true},
	{Kind: FieldMultiSelect, SQLite: "TEXT", Options: true}, {Kind: FieldCurrency, SQLite: "INTEGER", Options: false},
	{Kind: FieldJSON, SQLite: "TEXT", Options: false}, {Kind: FieldColor, SQLite: "TEXT", Options: false},
	{Kind: FieldLocation, SQLite: "TEXT", Options: false}, {Kind: FieldFile, SQLite: "TEXT", Options: false},
	{Kind: FieldMultiFile, SQLite: "TEXT", Options: false},
}

func FieldTypes() []FieldType { return append([]FieldType(nil), fieldTypes...) }

func fieldType(kind FieldKind) (FieldType, bool) {
	for _, t := range fieldTypes {
		if t.Kind == kind {
			return t, true
		}
	}
	return FieldType{}, false
}

func normalizeOptions(field Field) ([]string, error) {
	t, ok := fieldType(field.Kind)
	if !ok || (!t.Options && len(field.Options) != 0) || len(field.Options) > MaxOptions || (t.Options && len(field.Options) == 0) {
		return nil, ErrInvalid
	}
	if len(field.Options) == 0 {
		return nil, nil
	}
	out := make([]string, len(field.Options))
	seen := map[string]bool{}
	for i, option := range field.Options {
		name, ok := normalizedName(option)
		if !ok || seen[name] {
			return nil, ErrInvalid
		}
		seen[name] = true
		out[i] = name
	}
	return out, nil
}

var (
	phonePattern = regexp.MustCompile(`^\+?[0-9][0-9 ()-]{2,30}$`)
	colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

func hasOption(field Field, value string) bool {
	for _, option := range field.Options {
		if option == value {
			return true
		}
	}
	return false
}

// EncodeValue validates JSON input and produces a SQLite driver value. Null
// is distinct from false, zero and empty text. References are syntax-checked
// only; live resolution/authorization belongs to DS09 and the host.
func EncodeValue(field Field, raw json.RawMessage) (any, error) {
	fail := func() (any, error) { return nil, fmt.Errorf("%w: field %s (%s)", ErrValue, field.ID, field.Kind) }
	if !validKind(field.Kind) || len(raw) > MaxValueBytes || !utf8.Valid(raw) || !json.Valid(raw) {
		return fail()
	}
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		if field.Required {
			return fail()
		}
		return nil, nil
	}
	switch field.Kind {
	case FieldNumber:
		var n float64
		if json.Unmarshal(raw, &n) != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return fail()
		}
		return n, nil
	case FieldCurrency, FieldInteger, FieldDuration:
		// Currency is an integer count of minor units; never a binary float.
		var n int64
		if json.Unmarshal(raw, &n) != nil || n < -9007199254740991 || n > 9007199254740991 {
			return fail()
		}
		return n, nil
	case FieldCheckbox:
		var b bool
		if json.Unmarshal(raw, &b) != nil {
			return fail()
		}
		if b {
			return int64(1), nil
		}
		return int64(0), nil
	case FieldJSON:
		var out bytes.Buffer
		if json.Compact(&out, raw) != nil {
			return fail()
		}
		return out.String(), nil
	case FieldMultiSelect, FieldMultiFile, FieldMultiReference:
		var items []*string
		if json.Unmarshal(raw, &items) != nil || len(items) > MaxOptions {
			return fail()
		}
		values := make([]string, 0, len(items))
		seen := map[string]bool{}
		for _, item := range items {
			if item == nil {
				return fail()
			}
			v := *item
			values = append(values, v)
			if seen[v] {
				return fail()
			}
			seen[v] = true
			if field.Kind == FieldMultiSelect {
				if !hasOption(field, v) {
					return fail()
				}
			} else if err := validateFieldReference(field, v); err != nil {
				return fail()
			}
		}
		b, err := json.Marshal(values)
		if err != nil {
			return fail()
		}
		return string(b), nil
	case FieldLocation:
		var p []*float64
		if json.Unmarshal(raw, &p) != nil || len(p) != 2 || p[0] == nil || p[1] == nil || *p[0] < -180 || *p[0] > 180 || *p[1] < -90 || *p[1] > 90 || math.IsNaN(*p[0]) || math.IsNaN(*p[1]) {
			return fail()
		}
		b, err := json.Marshal(p)
		if err != nil {
			return fail()
		}
		return string(b), nil
	default:
		var v string
		if json.Unmarshal(raw, &v) != nil || !local.TextOK(v, MaxValueBytes) {
			return fail()
		}
		switch field.Kind {
		case FieldText:
			if len(v) > 4096 {
				return fail()
			}
		case FieldLongText:
		case FieldDate:
			if _, err := time.Parse("2006-01-02", v); err != nil {
				return fail()
			}
		case FieldDateTime:
			t, err := time.Parse(time.RFC3339Nano, v)
			if err != nil || t.UTC().Year() < 0 || t.UTC().Year() > 9999 {
				return fail()
			}
			v = t.UTC().Format("2006-01-02T15:04:05.000000000Z")
		case FieldEmail:
			a, err := mail.ParseAddress(v)
			if err != nil || a.Address != v || len(v) > 254 {
				return fail()
			}
		case FieldPhone:
			if !phonePattern.MatchString(v) {
				return fail()
			}
		case FieldSelect:
			if !hasOption(field, v) {
				return fail()
			}
		case FieldURL:
			u, err := url.Parse(v)
			if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
				return fail()
			}
		case FieldReference, FieldFile:
			if err := validateFieldReference(field, v); err != nil {
				return fail()
			}
		case FieldColor:
			if !colorPattern.MatchString(v) {
				return fail()
			}
			v = strings.ToLower(v)
		default:
			return fail()
		}
		return v, nil
	}
}

// DecodeValue returns the canonical JSON representation of a SQLite value.
// It rejects malformed stored values rather than silently coercing them.
func DecodeValue(field Field, stored any) (json.RawMessage, error) {
	var raw []byte
	var err error
	switch v := stored.(type) {
	case nil:
		raw = []byte("null")
	case int64:
		if field.Kind == FieldCheckbox {
			switch v {
			case 0:
				raw = []byte("false")
			case 1:
				raw = []byte("true")
			default:
				return nil, ErrValue
			}
		} else if (field.Kind == FieldCurrency || field.Kind == FieldInteger || field.Kind == FieldDuration) || field.Kind == FieldNumber {
			raw = []byte(strconv.FormatInt(v, 10))
		} else {
			return nil, ErrValue
		}
	case float64:
		if field.Kind != FieldNumber {
			return nil, ErrValue
		}
		raw, err = json.Marshal(v)
	case string:
		switch field.Kind {
		case FieldJSON, FieldMultiSelect, FieldMultiFile, FieldMultiReference, FieldLocation:
			raw = []byte(v)
		case FieldURL, FieldText, FieldLongText, FieldDate, FieldDateTime, FieldEmail, FieldPhone, FieldSelect, FieldReference, FieldFile, FieldColor:
			raw, err = json.Marshal(v)
		default:
			return nil, ErrValue
		}
	default:
		return nil, ErrValue
	}
	if err != nil {
		return nil, ErrValue
	}
	if _, err := EncodeValue(field, raw); err != nil {
		return nil, err
	}
	return json.RawMessage(raw), nil
}

func validateFieldReference(field Field, uri string) error {
	ref, err := protocol.ParseResourceRef(uri)
	if err != nil {
		return ErrValue
	}
	includes := func(items []string, value string) bool {
		if len(items) == 0 {
			return true
		}
		for _, item := range items {
			if item == value {
				return true
			}
		}
		return false
	}
	if !includes(field.Config.AllowedOwners, ref.Owner) || !includes(field.Config.AllowedTypes, ref.Type) {
		return ErrValue
	}
	return nil
}

func validateFieldConfig(field Field) error {
	c := field.Config
	if len(c.OptionLabels) > MaxOptions || len(c.AllowedOwners) > MaxOptions || len(c.AllowedTypes) > MaxOptions || c.Precision < 0 || c.Precision > 6 {
		return ErrInvalid
	}
	if c.Currency != "" && (field.Kind != FieldCurrency || len(c.Currency) != 3 || strings.IndexFunc(c.Currency, func(r rune) bool { return r < 'A' || r > 'Z' }) >= 0) {
		return ErrInvalid
	}
	for key, label := range c.OptionLabels {
		if !hasOption(field, key) {
			return ErrInvalid
		}
		if _, ok := normalizedName(label); !ok {
			return ErrInvalid
		}
	}
	if (len(c.AllowedOwners) > 0 || len(c.AllowedTypes) > 0) && field.Kind != FieldReference && field.Kind != FieldFile && field.Kind != FieldMultiFile && field.Kind != FieldMultiReference {
		return ErrInvalid
	}
	for _, owner := range c.AllowedOwners {
		if !(protocol.ResourceRef{Owner: owner, Type: "record", ID: "x"}).Valid() {
			return ErrInvalid
		}
	}
	for _, kind := range c.AllowedTypes {
		if !(protocol.ResourceRef{Owner: "milo.data", Type: kind, ID: "x"}).Valid() {
			return ErrInvalid
		}
	}
	if len(c.Default) > 0 {
		if _, err := EncodeValue(field, c.Default); err != nil {
			return err
		}
	}
	return nil
}
