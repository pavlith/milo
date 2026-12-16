package plugins

import (
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestResourceTypePresentation(t *testing.T) {
	m := basicManifest()
	m.Dictionaries = protocol.Dictionaries{
		"en": {"resource.record": "Record"},
		"ru": {"resource.record": "Запись"},
	}
	p := protocol.ResourceTypePresentation{Title: "Fallback", TitleKey: "resource.record", Icon: "table"}
	got := resourcePresentation(m, &p)
	if got == nil || got.Title.EN != "Record" || got.Title.RU != "Запись" || got.Icon != "table" {
		t.Fatalf("localized presentation: %+v", got)
	}
	delete(m.Dictionaries["ru"], "resource.record")
	if got := resourcePresentation(m, &p); got == nil || got.Title.RU != "Record" {
		t.Fatalf("English fallback: %+v", got)
	}
	for _, invalid := range []protocol.ResourceTypePresentation{
		{Title: ""},
		{Title: "x\n"},
		{Title: strings.Repeat("x", 161)},
		{Title: "Record", TitleKey: "missing"},
		{Title: "Record", Icon: "https://example.test/icon.svg"},
	} {
		if validResourcePresentation(m, &invalid) {
			t.Fatalf("invalid presentation accepted: %+v", invalid)
		}
	}
	if !validResourcePresentation(m, nil) || resourcePresentation(m, nil) != nil {
		t.Fatal("optional presentation rejected")
	}
}
