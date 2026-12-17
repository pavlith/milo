package data

import (
	"encoding/json"
	dataapi "github.com/pavlith/milo/sdk/go/data"
	"strings"
)

const MaxFilterNodes = 64
const MaxFilterDepth = 8

type Filter = dataapi.Filter

type filterCompiler struct {
	fields map[string]Field
	nodes  int
	args   []any
}

func (c *filterCompiler) compile(f Filter, depth int) (string, error) {
	c.nodes++
	if c.nodes > MaxFilterNodes || depth > MaxFilterDepth {
		return "", ErrInvalid
	}
	switch f.Op {
	case "and", "or", "not":
		if f.FieldID != "" || len(f.Value) != 0 || len(f.Children) == 0 || (f.Op == "not" && len(f.Children) != 1) {
			return "", ErrInvalid
		}
		parts := make([]string, 0, len(f.Children))
		for _, child := range f.Children {
			p, err := c.compile(child, depth+1)
			if err != nil {
				return "", err
			}
			parts = append(parts, p)
		}
		if f.Op == "not" {
			return "(NOT " + parts[0] + ")", nil
		}
		join := " AND "
		if f.Op == "or" {
			join = " OR "
		}
		return "(" + strings.Join(parts, join) + ")", nil
	}
	field, ok := c.fields[f.FieldID]
	if !ok || len(f.Children) != 0 {
		return "", ErrInvalid
	}
	col, err := columnName(field.ID)
	if err != nil {
		return "", err
	}
	if f.Op == "isNull" || f.Op == "isNotNull" {
		if len(f.Value) != 0 {
			return "", ErrInvalid
		}
		if f.Op == "isNull" {
			return "(" + col + " IS NULL)", nil
		}
		return "(" + col + " IS NOT NULL)", nil
	}
	if len(f.Value) == 0 {
		return "", ErrInvalid
	}
	var expr string
	var value any
	switch f.Op {
	case "eq", "ne", "lt", "lte", "gt", "gte":
		if !scalarFilter(field.Kind) {
			return "", ErrInvalid
		}
		if f.Op != "eq" && f.Op != "ne" && !orderedFilter(field.Kind) {
			return "", ErrInvalid
		}
		field.Required = false
		value, err = EncodeValue(field, f.Value)
		if err != nil {
			return "", err
		}
		if value == nil {
			return "", ErrInvalid
		}
		op := map[string]string{"eq": "=", "ne": "<>", "lt": "<", "lte": "<=", "gt": ">", "gte": ">="}[f.Op]
		expr = col + op + "?"
	case "between", "in", "notIn", "hasAny", "hasAll":
		var values []json.RawMessage
		if json.Unmarshal(f.Value, &values) != nil || len(values) == 0 || len(values) > MaxOptions {
			return "", ErrInvalid
		}
		if f.Op == "between" && (len(values) != 2 || !orderedFilter(field.Kind)) {
			return "", ErrInvalid
		}
		if (f.Op == "in" || f.Op == "notIn") && !scalarFilter(field.Kind) {
			return "", ErrInvalid
		}
		member := f.Op == "hasAny" || f.Op == "hasAll"
		if member {
			switch field.Kind {
			case FieldMultiSelect:
				field.Kind = FieldSelect
			case FieldMultiFile, FieldMultiReference:
				field.Kind = FieldFile
			default:
				return "", ErrInvalid
			}
		}
		field.Required = false
		parts := make([]string, 0, len(values))
		for _, raw := range values {
			v, e := EncodeValue(field, raw)
			if e != nil {
				return "", e
			}
			if v == nil {
				return "", ErrInvalid
			}
			c.args = append(c.args, v)
			if member {
				parts = append(parts, "EXISTS(SELECT 1 FROM json_each("+col+") WHERE value=?)")
			} else {
				parts = append(parts, "?")
			}
		}
		if member {
			join := " OR "
			if f.Op == "hasAll" {
				join = " AND "
			}
			return "COALESCE((" + strings.Join(parts, join) + "),0)", nil
		}
		if f.Op == "between" {
			return "COALESCE((" + col + " BETWEEN ? AND ?),0)", nil
		}
		op := " IN "
		if f.Op == "notIn" {
			op = " NOT IN "
		}
		return "COALESCE((" + col + op + "(" + strings.Join(parts, ",") + ")),0)", nil
	case "contains", "notContains", "startsWith", "endsWith":
		switch field.Kind {
		case FieldText, FieldLongText, FieldEmail, FieldPhone:
		default:
			return "", ErrInvalid
		}
		value, err = EncodeValue(Field{ID: field.ID, Kind: FieldText}, f.Value)
		if err != nil {
			return "", err
		}
		if value == nil || value == "" {
			return "", ErrInvalid
		}
		switch f.Op {
		case "notContains":
			expr = "instr(" + col + ",?)=0"
		case "contains":
			expr = "instr(" + col + ",?)>0"
		case "startsWith":
			expr = "instr(" + col + ",?)=1"
		case "endsWith":
			expr = "substr(" + col + ",-length(?))=?"
			c.args = append(c.args, value)
		}
	case "has":
		if field.Kind != FieldMultiSelect && field.Kind != FieldMultiFile && field.Kind != FieldMultiReference {
			return "", ErrInvalid
		}
		if field.Kind == FieldMultiSelect {
			field.Kind = FieldSelect
		} else {
			field.Kind = FieldFile
		}
		value, err = EncodeValue(field, f.Value)
		if err != nil {
			return "", err
		}
		if value == nil {
			return "", ErrInvalid
		}
		expr = "EXISTS(SELECT 1 FROM json_each(" + col + ") WHERE value=?)"
	default:
		return "", ErrInvalid
	}
	c.args = append(c.args, value)
	return "COALESCE((" + expr + "),0)", nil
}

func scalarFilter(k FieldKind) bool {
	switch k {
	case FieldJSON, FieldMultiSelect, FieldMultiFile, FieldMultiReference, FieldLocation:
		return false
	default:
		return validKind(k)
	}
}

func orderedFilter(k FieldKind) bool {
	switch k {
	case FieldInteger, FieldDuration, FieldNumber, FieldCurrency, FieldDate, FieldDateTime, FieldText, FieldLongText:
		return true
	default:
		return false
	}
}
