//go:build linux

package plugins

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDevelopmentPackageOverridesInstalledCopyAndStartsActive(t *testing.T) {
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
	if err != nil || len(packages) != 2 {
		t.Fatalf("unexpected catalog: %+v, %v", packages, err)
	}
	states := make(map[string]string)
	for _, pkg := range packages {
		states[pkg.ID] = pkg.State
	}
	if states[m.ID] != "active" || states[other.ID] != "disabled" {
		t.Fatalf("unexpected plugin states: %v", states)
	}
	w.Deactivate(m.ID, activation.Session)
	if err := w.Uninstall(m.ID); err == nil {
		t.Fatal("uninstall removed a package supplied by the development launcher")
	}
	html, err := os.ReadFile(filepath.Join(h.packages, m.ID, m.Version, "ui.html"))
	if err != nil || string(html) != "<p>fixture</p>" {
		t.Fatalf("installed document = %q, %v", html, err)
	}
}
