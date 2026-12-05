package plugins

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPluginStorageMigration(t *testing.T) {
	root := t.TempDir()
	old, current := filepath.Join(root, "extensions"), filepath.Join(root, "plugins")
	files := []string{"data/example.owner/settings.json", "packages/example.owner/1.0.0/manifest.json"}
	for _, file := range files {
		path := filepath.Join(old, file)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(file), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if err := movePluginStorage(current); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range files {
		if value, err := os.ReadFile(filepath.Join(current, file)); err != nil || string(value) != file {
			t.Fatalf("migration lost %s: %q, %v", file, value, err)
		}
	}
	if err := os.Mkdir(old, 0700); err != nil {
		t.Fatal(err)
	}
	if err := movePluginStorage(current); err == nil {
		t.Fatal("migration attempted to overwrite a second profile")
	}
}
