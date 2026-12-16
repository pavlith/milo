package backend

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestCellValueContract(t *testing.T) {
	raw, err := os.ReadFile("../testdata/cell-values.json")
	must(t, err)
	var cases []struct {
		Kind string `json:"kind"`
		Raw string `json:"raw"`
		Valid bool `json:"valid"`
	}
	must(t, json.Unmarshal(raw, &cases))
	for i, item := range cases {
		got, err := NormalizeCellValue(item.Kind, json.RawMessage(item.Raw))
		if (err == nil) != item.Valid {
			t.Errorf("case %d (%s): valid=%v, got %v", i, item.Kind, item.Valid, err)
		}
		if err == nil {
			again, err := NormalizeCellValue(item.Kind, got)
			if err != nil || string(again) != string(got) {
				t.Errorf("case %d is not stable: %s %v", i, again, err)
			}
		}
	}
	if got, err := NormalizeCellValue("number", json.RawMessage("-0")); err != nil || string(got) != "0" {
		t.Fatalf("negative zero: %s %v", got, err)
	}
	if _, err := NormalizeCellValue("text", json.RawMessage{'"', 0xff, '"'}); err == nil {
		t.Fatal("invalid UTF-8 accepted")
	}
	if _, err := NormalizeCellValue("number", json.RawMessage(strings.Repeat(" ", maxCellJSONBytes)+"1")); err == nil {
		t.Fatal("oversized raw value accepted")
	}
}

func TestCellChangesMatchSchema(t *testing.T) {
	a, b := strings.Repeat("a", 32), strings.Repeat("b", 32)
	properties := []CollectionProperty{{ID: a, Kind: "number"}, {ID: b, Kind: "text"}}
	valid := []CellChange{{PropertyID: a, Value: json.RawMessage("0")}, {PropertyID: b, Value: json.RawMessage("null")}}
	got, err := NormalizeCellChanges(properties, valid)
	must(t, err)
	if len(got) != 2 || string(got[0].Value) != "0" || string(got[1].Value) != "null" {
		t.Fatalf("patch: %+v", got)
	}
	for _, patch := range [][]CellChange{
		nil,
		{{PropertyID: a}},
		{{PropertyID: a, Value: json.RawMessage("false")}},
		{valid[0], valid[0]},
		{{PropertyID: strings.Repeat("c", 32), Value: json.RawMessage("null")}},
		{valid[0], {PropertyID: b, Value: json.RawMessage("[]")}},
	} {
		if result, err := NormalizeCellChanges(properties, patch); err == nil || result != nil {
			t.Fatalf("invalid patch returned partial result: %+v %v", result, err)
		}
	}
	if _, err := NormalizeCellChanges(append(properties, properties[0]), valid); err == nil {
		t.Fatal("duplicate property definition accepted")
	}
}
