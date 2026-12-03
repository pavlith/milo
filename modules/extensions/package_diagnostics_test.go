package extensions

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackageDiagnostics(t *testing.T) {
	m := basicManifest()
	m.Entrypoints.Backend = map[string]string{"linux-amd64": "mail"}
	dir := writeFixture(t, m)
	binary := filepath.Join(dir, "mail")
	if err := os.Remove(binary); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	check := func(want string) {
		t.Helper()
		_, err := readPackage(dir, "linux-amd64")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("want %q, got %v", want, err)
		}
	}
	check("cannot read backend mail")
	if err := os.WriteFile(binary, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	check("backend has no execute permission")
	if err := os.Chmod(binary, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := readPackage(dir, "linux-amd64"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "manifest.json")); err != nil {
		t.Fatal(err)
	}
	check("select the built package directory containing manifest.json")
}
