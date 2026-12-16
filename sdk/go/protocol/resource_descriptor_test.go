package protocol

import (
	"encoding/json"
	"os"
	"testing"
)

func TestResourceDescriptorContract(t *testing.T) {
	data, err := os.ReadFile("testdata/resource-descriptors.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		Valid   []json.RawMessage
		Invalid []json.RawMessage
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, raw := range cases.Valid {
		var d ResourceDescriptor
		if err := Decode(raw, &d); err != nil || !d.ValidFor(d.Ref) {
			t.Fatalf("valid descriptor %d: %+v %v", i, d, err)
		}
		other := d.Ref
		other.ID += "x"
		if d.ValidFor(other) {
			t.Fatal("foreign response accepted")
		}
		encoded, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		var roundtrip ResourceDescriptor
		if err := Decode(encoded, &roundtrip); err != nil || !roundtrip.ValidFor(d.Ref) {
			t.Fatalf("roundtrip %d: %+v %v", i, roundtrip, err)
		}
	}
	for i, raw := range cases.Invalid {
		var d ResourceDescriptor
		if err := Decode(raw, &d); err == nil && d.Valid() {
			t.Fatalf("invalid descriptor %d accepted: %+v", i, d)
		}
	}
}

func TestResourceLookupValidFor(t *testing.T) {
	ref := ResourceRef{Owner: "example.notes", Type: "block", ID: "b1"}
	projection := ResourceProjection{Ref: ref, Title: "Block", Revision: ""}
	for _, lookup := range []ResourceLookup{
		{Status: "found", Resource: &projection},
		{Status: "missing"},
	} {
		if !lookup.ValidFor(ref) {
			t.Fatalf("valid lookup rejected: %+v", lookup)
		}
	}
	other := projection
	other.Ref.ID = "b2"
	invalid := projection
	invalid.Title = ""
	for _, lookup := range []ResourceLookup{
		{Status: "found"},
		{Status: "found", Resource: &other},
		{Status: "found", Resource: &invalid},
		{Status: "missing", Resource: &projection},
		{Status: "unavailable"},
	} {
		if lookup.ValidFor(ref) {
			t.Fatalf("invalid lookup accepted: %+v", lookup)
		}
	}
}
