package protocol

import (
	"encoding/json"
	"os"
	"regexp"
	"strconv"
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
		Multiple    struct {
			Request ResourceContentRequest `json:"request"`
			Valid   json.RawMessage        `json:"valid"`
			Invalid []json.RawMessage      `json:"invalid"`
		} `json:"multiple"`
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
	var multiple ResourceContent
	if err := Decode(fixture.Multiple.Valid, &multiple); err != nil || !multiple.ValidFor(fixture.Multiple.Request) {
		t.Fatalf("valid multi-fragment wire fixture rejected: %v", err)
	}
	for i, entry := range fixture.Multiple.Invalid {
		var content ResourceContent
		if err := Decode(entry, &content); err == nil && content.ValidFor(fixture.Multiple.Request) {
			t.Fatalf("invalid multi-fragment wire fixture %d accepted: %s", i, entry)
		}
	}
}

func TestTypeScriptResourceContentLimits(t *testing.T) {
	// The TypeScript SDK re-exports the canonical data-contract module.
	// Verify the actual declarations, not the compatibility entrypoint.
	raw, err := os.ReadFile("../../../pkgs/data-contract/src/resource.ts")
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{
		"resourceContentVersion":         ResourceContentVersion,
		"maxResourceContentBytes":        MaxResourceContentBytes,
		"maxResourceContentDependencies": MaxResourceContentDependencies,
		"maxResourceContentFragments":    MaxResourceContentFragments,
		"maxResourceContentQueryBytes":   MaxResourceContentQueryBytes,
		"maxResourceContentHeadingBytes": MaxResourceContentHeadingBytes,
		"maxResourceContentPosition":     MaxResourceContentPosition,
		"maxResourceFragmentIDBytes":     maxResourceFragmentIDBytes,
		"maxResourceRevisionBytes":       MaxResourceRevisionBytes,
		"maxResourceTitleBytes":          MaxResourceTitleBytes,
	} {
		pattern := regexp.MustCompile(`\bconst\s+` + name + `\s*=\s*([0-9]+)\b`)
		got := pattern.FindSubmatch(raw)
		if got == nil || string(got[1]) != strconv.Itoa(want) {
			t.Errorf("resource.ts: %s must match the Go limit %d", name, want)
		}
	}
}
