package plugins

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pavlith/milo/plugins/contact"
	"github.com/pavlith/milo/plugins/mail"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestLocalizedPackage(t *testing.T) {
	manifest := basicManifest()
	if _, err := readPackage(writeFixture(t, manifest), "linux-amd64"); err != nil {
		t.Fatalf("legacy manifest: %v", err)
	}

	manifest.NameKey = "plugin.name"
	manifest.Localization = map[string]string{"en": "locale/en.json"}
	makePackage := func(t *testing.T, m protocol.Manifest, dictionary string) string {
		t.Helper()
		dir := writeFixture(t, m)
		if err := os.Mkdir(filepath.Join(dir, "locale"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "locale/en.json"), []byte(dictionary), 0600); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	valid := `{"plugin.name":"Localized fixture"}`
	dir := makePackage(t, manifest, valid)
	loaded, err := readPackage(dir, "linux-amd64")
	if err != nil {
		t.Fatal(err)
	}
	if en, ru := metadataText(loaded, loaded.NameKey, loaded.Name); en != "Localized fixture" || ru != en {
		t.Fatalf("English-only fallback: %q, %q", en, ru)
	}

	for _, test := range []struct {
		name, dictionary, locale, path string
	}{
		{"duplicate", `{"plugin.name":"First","plugin.name":"Second"}`, "en", "locale/en.json"},
		{"missing key", `{}`, "en", "locale/en.json"},
		{"non-string", `{"plugin.name":null}`, "en", "locale/en.json"},
		{"unsupported locale", valid, "fr", "locale/en.json"},
		{"traversal", valid, "en", "../en.json"},
		{"oversized", strings.Repeat(" ", maxManifest+1), "en", "locale/en.json"},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := manifest
			m.Localization = map[string]string{test.locale: test.path}
			if _, err := readPackage(makePackage(t, m, test.dictionary), "linux-amd64"); err == nil {
				t.Fatal("invalid localization accepted")
			}
		})
	}

	t.Run("symlinked locale directory", func(t *testing.T) {
		dir := writeFixture(t, manifest)
		target := makePackage(t, manifest, valid)
		if err := os.Symlink(filepath.Join(target, "locale"), filepath.Join(dir, "locale")); err != nil {
			t.Fatal(err)
		}
		if _, err := readPackage(dir, "linux-amd64"); err == nil {
			t.Fatal("symlinked localization accepted")
		}
	})
}

func TestFirstPartyBundledDictionaries(t *testing.T) {
	bundles := []Bundle{testBundle(), testBundle()}
	bundles[0].Manifest, bundles[0].Locales = contact.BundledManifest(), contact.Locales
	bundles[1].Manifest, bundles[1].Locales = mail.BundledManifest(), mail.Locales
	host, err := newBundled(t.TempDir(), Services{}, nil, "android-arm64", bundles)
	if err != nil {
		t.Fatal(err)
	}
	items, err := host.list()
	if err != nil || len(items) != 2 {
		t.Fatalf("bundled catalog: %+v, %v", items, err)
	}
	for _, item := range items {
		if item.State != "disabled" || item.Dictionaries["ru"][item.Manifest.NameKey] == "" {
			t.Fatalf("missing Android metadata locale for %s", item.ID)
		}
	}
	m := host.bundles["pavlith.mail"].Manifest
	ref := &protocol.MessageRef{Key: "selectedMessages", Args: []string{"{0}"}}
	en, ru, ok := messageText(m, ref, "", 200)
	if !ok || en != "Selected messages: {0}" || ru != "Выбрано писем: {0}" {
		t.Fatalf("unexpected interpolation: %q, %q", en, ru)
	}
	ref.Args = nil
	if _, _, ok := messageText(m, ref, "", 200); ok {
		t.Fatal("missing message argument accepted")
	}
	ref.Args = []string{"{0}"}
	if _, _, ok := messageText(host.bundles["pavlith.contact"].Manifest, ref, "", 200); ok {
		t.Fatal("another plugin's translation was accessible")
	}
}
