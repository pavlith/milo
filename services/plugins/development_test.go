//go:build linux

package plugins

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestFirstPartyLinuxManifests(t *testing.T) {
	paths, err := filepath.Glob("../../plugins/*/manifest.json")
	if err != nil || len(paths) == 0 {
		t.Fatalf("find first-party manifests: %v", err)
	}
	for _, path := range paths {
		dir := filepath.Dir(path)
		t.Run(filepath.Base(dir), func(t *testing.T) {
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			data, err := readBounded(root, "manifest.json", maxManifest)
			if err != nil {
				t.Fatal(err)
			}
			var manifest protocol.Manifest
			if err := protocol.Decode(data, &manifest); err != nil {
				t.Fatal(err)
			}
			if err := loadDictionaries(&manifest, func(name string) ([]byte, error) {
				return readPackageDictionary(root, name)
			}); err != nil {
				t.Fatal(err)
			}
			if err := validateManifest(manifest, "linux-amd64"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDevelopmentCatalogIsIsolatedAndStartsActive(t *testing.T) {
	root := t.TempDir()
	m := basicManifest()
	development := writeFixture(t, m)
	if err := os.WriteFile(filepath.Join(development, "ui.html"), []byte("<p>fresh build</p>"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(development, filepath.Join(root, "fixture")); err != nil {
		t.Fatal(err)
	}
	installed := writeFixture(t, m)
	other := basicManifest()
	other.ID = "example.other"
	otherPackage := writeFixture(t, other)
	h, _ := testHost(t, func(dir string, services Services) *Host {
		host := New(dir, services, nil)
		for _, source := range []string{installed, otherPackage} {
			if err := host.install(source); err != nil {
				t.Fatal(err)
			}
		}
		if err := host.UseDevelopmentPackages(root); err != nil {
			t.Fatal(err)
		}
		return host
	})
	w := NewWorkbench(h)
	activation, err := w.Active(m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if html, err := w.Document(m.ID, activation.Session); err != nil || html != "<p>fresh build</p>" {
		t.Fatalf("development document = %q, %v", html, err)
	}
	packages, err := w.List()
	if err != nil || len(packages) != 1 || packages[0].ID != m.ID || packages[0].State != "active" {
		t.Fatalf("unexpected catalog: %+v, %v", packages, err)
	}
	if _, err := w.Prepare(t.Context(), other.ID); err == nil {
		t.Fatal("activated a plugin outside the development catalog")
	}
	if err := w.Uninstall(other.ID); err == nil {
		t.Fatal("removed a hidden installed plugin")
	}
	if err := w.Install(writeFixture(t, basicManifest())); err == nil {
		t.Fatal("installed a plugin during a development session")
	}
	w.Deactivate(m.ID, activation.Session)
	if err := w.Uninstall(m.ID); err == nil {
		t.Fatal("uninstall removed a package supplied by the development launcher")
	}
	html, err := os.ReadFile(filepath.Join(h.packages, m.ID, m.Version, "ui.html"))
	if err != nil || string(html) != "<p>fixture</p>" {
		t.Fatalf("installed document = %q, %v", html, err)
	}
	if _, err := os.Stat(filepath.Join(h.packages, other.ID, other.Version, "manifest.json")); err != nil {
		t.Fatal(err)
	}
}
