package data

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
)

const MaxExpressionNodes = 128
const MaxExpressionDepth = 16

type Expression = dataapi.Expression

// expressionReferences validates the entire AST, including branches that will
// not execute. There are no loops, dynamic property access, SQL or scripts.
func expressionReferences(expression Expression) ([]string, error) {
	refs := make([]string, 0)
	nodes := 0
	var visit func(Expression, int) error
	visit = func(e Expression, depth int) error {
		nodes++
		if nodes > MaxExpressionNodes || depth > MaxExpressionDepth {
			return ErrInvalid
		}
		if e.Op == "field" {
			if !local.ValidID(e.FieldID) || len(e.Args) > 0 || len(e.Value) > 0 {
				return ErrInvalid
			}
			refs = append(refs, e.FieldID)
			return nil
		}
		if e.Op == "literal" {
			if e.FieldID != "" || len(e.Args) > 0 || len(e.Value) > MaxValueBytes || !json.Valid(e.Value) {
				return ErrInvalid
			}
			return nil
		}
		if e.FieldID != "" || len(e.Value) > 0 {
			return ErrInvalid
		}
		minArgs, maxArgs := 0, 0
		switch e.Op {
		case "add", "subtract", "multiply", "divide", "mod", "eq", "ne", "lt", "lte", "gt", "gte", "contains", "dateDiff", "dateAdd":
			minArgs, maxArgs = 2, 2
		case "not", "negate", "lower", "upper", "trim", "length", "year", "month", "day", "isNull":
			minArgs, maxArgs = 1, 1
		case "if":
			minArgs, maxArgs = 3, 3
		case "and", "or", "concat", "coalesce":
			minArgs, maxArgs = 1, 16
		default:
			return ErrInvalid
		}
		if len(e.Args) < minArgs || len(e.Args) > maxArgs {
			return ErrInvalid
		}
		for _, arg := range e.Args {
			if err := visit(arg, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(expression, 1); err != nil {
		return nil, err
	}
	return refs, nil
}

func evaluateExpression(e Expression, field func(string) (any, error), depth int) (any, error) {
	if depth > MaxExpressionDepth {
		return nil, ErrInvalid
	}
	switch e.Op {
	case "field":
		return field(e.FieldID)
	case "literal":
		var v any
		err := json.Unmarshal(e.Value, &v)
		return v, err
	case "if":
		condition, err := evaluateExpression(e.Args[0], field, depth+1)
		if err != nil {
			return nil, err
		}
		if condition == nil {
			return nil, nil
		}
		b, ok := condition.(bool)
		if !ok {
			return nil, ErrValue
		}
		branch := 2
		if b {
			branch = 1
		}
		return evaluateExpression(e.Args[branch], field, depth+1)
	case "coalesce":
		for _, arg := range e.Args {
			v, err := evaluateExpression(arg, field, depth+1)
			if err != nil {
				return nil, err
			}
			if v != nil {
				return v, nil
			}
		}
		return nil, nil
	case "and", "or":
		unknown := false
		for _, arg := range e.Args {
			v, err := evaluateExpression(arg, field, depth+1)
			if err != nil {
				return nil, err
			}
			if v == nil {
				unknown = true
				continue
			}
			b, ok := v.(bool)
			if !ok {
				return nil, ErrValue
			}
			if e.Op == "and" && !b {
				return false, nil
			}
			if e.Op == "or" && b {
				return true, nil
			}
		}
		if unknown {
			return nil, nil
		}
		return e.Op == "and", nil
	}
	values := make([]any, len(e.Args))
	for i, arg := range e.Args {
		v, err := evaluateExpression(arg, field, depth+1)
		if err != nil {
			return nil, err
		}
		values[i] = v
	}
	if e.Op == "isNull" {
		return values[0] == nil, nil
	}
	if e.Op == "eq" || e.Op == "ne" {
		equal := reflect.DeepEqual(values[0], values[1])
		if e.Op == "ne" {
			equal = !equal
		}
		return equal, nil
	}
	for _, v := range values {
		if v == nil {
			return nil, nil
		}
	}
	numeric := func(i int) (float64, error) {
		v, ok := values[i].(float64)
		if !ok || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, ErrValue
		}
		return v, nil
	}
	text := func(i int) (string, error) {
		v, ok := values[i].(string)
		if !ok {
			return "", ErrValue
		}
		return v, nil
	}
	date := func(i int) (time.Time, error) {
		s, err := text(i)
		if err != nil {
			return time.Time{}, err
		}
		t, err := time.Parse(time.RFC3339Nano, s)
		if err != nil {
			t, err = time.Parse("2006-01-02", s)
		}
		return t, err
	}
	switch e.Op {
	case "add", "subtract", "multiply", "divide", "mod", "negate":
		a, err := numeric(0)
		if err != nil {
			return nil, err
		}
		result := -a
		if e.Op != "negate" {
			b, err := numeric(1)
			if err != nil {
				return nil, err
			}
			switch e.Op {
			case "add":
				result = a + b
			case "subtract":
				result = a - b
			case "multiply":
				result = a * b
			case "divide":
				if b == 0 {
					return nil, nil
				}
				result = a / b
			case "mod":
				if b == 0 {
					return nil, nil
				}
				result = math.Mod(a, b)
			}
		}
		if math.IsNaN(result) || math.IsInf(result, 0) {
			return nil, ErrValue
		}
		return result, nil
	case "lt", "lte", "gt", "gte":
		comparison := 0
		switch a := values[0].(type) {
		case float64:
			b, err := numeric(1)
			if err != nil {
				return nil, err
			}
			if a < b {
				comparison = -1
			} else if a > b {
				comparison = 1
			}
		case string:
			b, err := text(1)
			if err != nil {
				return nil, err
			}
			comparison = strings.Compare(a, b)
		default:
			return nil, ErrValue
		}
		switch e.Op {
		case "lt":
			return comparison < 0, nil
		case "lte":
			return comparison <= 0, nil
		case "gt":
			return comparison > 0, nil
		default:
			return comparison >= 0, nil
		}
	case "not":
		b, ok := values[0].(bool)
		if !ok {
			return nil, ErrValue
		}
		return !b, nil
	case "concat":
		var out strings.Builder
		for i := range values {
			v, err := text(i)
			if err != nil {
				return nil, err
			}
			if out.Len()+len(v) > MaxValueBytes {
				return nil, ErrRecordSize
			}
			out.WriteString(v)
		}
		return out.String(), nil
	case "contains":
		a, err := text(0)
		if err != nil {
			return nil, err
		}
		b, err := text(1)
		return strings.Contains(a, b), err
	case "lower", "upper", "trim", "length":
		a, err := text(0)
		if err != nil {
			return nil, err
		}
		switch e.Op {
		case "lower":
			return strings.ToLower(a), nil
		case "upper":
			return strings.ToUpper(a), nil
		case "trim":
			return strings.TrimSpace(a), nil
		default:
			return float64(utf8.RuneCountInString(a)), nil
		}
	case "year", "month", "day":
		t, err := date(0)
		if err != nil {
			return nil, ErrValue
		}
		switch e.Op {
		case "year":
			return float64(t.UTC().Year()), nil
		case "month":
			return float64(t.UTC().Month()), nil
		default:
			return float64(t.UTC().Day()), nil
		}
	case "dateDiff":
		a, err := date(0)
		if err != nil {
			return nil, ErrValue
		}
		b, err := date(1)
		if err != nil {
			return nil, ErrValue
		}
		return float64(a.Unix()-b.Unix()) / 86400, nil
	case "dateAdd":
		a, err := date(0)
		if err != nil {
			return nil, ErrValue
		}
		days, err := numeric(1)
		if err != nil || math.Trunc(days) != days || math.Abs(days) > 365000 {
			return nil, ErrValue
		}
		result := a.UTC().AddDate(0, 0, int(days))
		if result.Year() < 0 || result.Year() > 9999 {
			return nil, ErrValue
		}
		return result.Format("2006-01-02T15:04:05.000000000Z"), nil
	}
	return nil, ErrInvalid
}
