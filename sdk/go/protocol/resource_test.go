package protocol

import (
	"encoding/json"
	"os"
	"testing"
)

func TestResourceRefContract(t *testing.T) {
	data, err := os.ReadFile("testdata/resource-refs.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		Valid []struct {
			ResourceRef
			URI string `json:"uri"`
		}
		Invalid []string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases.Valid {
		ref, err := ParseResourceRef(c.URI)
		if err != nil || ref != c.ResourceRef || !ref.Valid() || ref.URI() != c.URI {
			t.Errorf("valid URI %q: ref=%+v err=%v", c.URI, ref, err)
		}
		wire, err := json.Marshal(ref)
		if err != nil {
			t.Fatal(err)
		}
		var decoded ResourceRef
		if err := Decode(wire, &decoded); err != nil || decoded != ref {
			t.Errorf("wire round trip: %+v %v", decoded, err)
		}
	}
	for _, uri := range cases.Invalid {
		if ref, err := ParseResourceRef(uri); err == nil || ref != (ResourceRef{}) {
			t.Errorf("accepted invalid URI %q", uri)
		}
	}
	if (ResourceRef{}).Valid() || (ResourceRef{}).URI() != "" {
		t.Fatal("accepted empty reference")
	}
}
