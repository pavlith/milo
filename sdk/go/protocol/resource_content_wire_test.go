package protocol

import (
	"encoding/json"
	"os"
	"testing"
)

func TestResourceContentWireFixture(t *testing.T) {
	raw, err := os.ReadFile("testdata/resource-content-wire.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Request     ResourceContentRequest `json:"request"`
		Available   json.RawMessage        `json:"available"`
		Unavailable json.RawMessage        `json:"unavailable"`
	}
	if err := Decode(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	for i, entry := range []json.RawMessage{fixture.Available, fixture.Unavailable} {
		var content ResourceContent
		if err := Decode(entry, &content); err != nil || !content.ValidFor(fixture.Request) || content.Supported != (i == 0) {
			t.Fatalf("invalid wire fixture: %s (%v)", entry, err)
		}
	}
}
