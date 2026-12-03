package settings

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
)

func startSettings(t *testing.T, path string, extra ...lifecycle.Definition) *Service {
	t.Helper()
	service := New(path, slog.New(slog.DiscardHandler), nil)
	manager := lifecycle.NewManager(slog.New(slog.DiscardHandler))
	for _, definition := range append([]lifecycle.Definition{service.Definition()}, extra...) {
		if err := manager.Register(definition); err != nil {
			t.Fatal(err)
		}
	}
	if err := manager.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := manager.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return service
}

func TestSettingsPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "settings.json")
	first := startSettings(t, path)
	if err := first.Set(ID, Theme, Value{Text: "purple"}); err == nil {
		t.Fatal("invalid theme accepted")
	}
	if err := first.Set(ID, Theme, Value{Text: "dark"}); err != nil {
		t.Fatal(err)
	}
	second := startSettings(t, path)
	theme, err := second.Get(Theme)
	if err != nil || theme.Value.Text != "dark" || !theme.Overridden {
		t.Fatalf("wrong persisted theme: %+v, %v", theme, err)
	}
	if err := second.ResetCategory(ID, "appearance"); err != nil {
		t.Fatal(err)
	}
	third := startSettings(t, path)
	theme, _ = third.Get(Theme)
	if theme.Value.Text != "system" || theme.Overridden {
		t.Fatal("reset theme did not persist")
	}
}

func TestSettingsRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("{invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	service := startSettings(t, path)
	if files, _ := filepath.Glob(path + ".invalid-*"); len(files) != 1 {
		t.Fatal("invalid settings were not preserved")
	}
	if entry, _ := service.Get(Theme); entry.Value.Text != "system" {
		t.Fatal("settings recovery did not use default theme")
	}
	future := []byte(`{"version":2,"values":["future format"]}`)
	if err := os.WriteFile(path, future, 0600); err != nil {
		t.Fatal(err)
	}
	next := startSettings(t, path)
	if err := next.Reset(ID, Theme); err == nil {
		t.Fatal("newer version was writable")
	}
	if got, _ := os.ReadFile(path); string(got) != string(future) {
		t.Fatal("newer version was replaced")
	}
}

func TestSettingsOwnerIsolationAndCopies(t *testing.T) {
	service := startSettings(t, filepath.Join(t.TempDir(), "settings.json"))
	owner, other := &lifecycle.Scope{}, &lifecycle.Scope{}
	schema := func(id string) Schema {
		return Schema{ID: id, Category: "general", Label: id, Kind: Boolean, Default: Flag(true)}
	}
	if err := service.Register(owner, "ext", schema("ext.flag")); err != nil {
		t.Fatal(err)
	}
	if err := service.Register(other, "ext.other", schema("ext.other.flag")); err != nil {
		t.Fatal(err)
	}
	if err := service.Set("ext", "ext.other.flag", Flag(false)); err == nil {
		t.Fatal("nested owner bypassed ownership check")
	}
	if err := service.Set("ext.other", "ext.other.flag", Flag(false)); err != nil {
		t.Fatal(err)
	}
	if err := service.ResetCategory("ext", "general"); err != nil {
		t.Fatal(err)
	}
	entry, _ := service.Get("ext.other.flag")
	if !entry.Overridden || *entry.Value.Enabled {
		t.Fatal("category reset changed another owner")
	}
	*entry.Value.Enabled = true
	entry, _ = service.Get("ext.other.flag")
	if *entry.Value.Enabled {
		t.Fatal("Get exposed mutable state")
	}
}

func TestImportMobileTheme(t *testing.T) {
	for _, existing := range []string{"", "system", "light"} {
		t.Run("override="+existing, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			workbench := NewWorkbench(startSettings(t, path))
			if existing != "" {
				if err := workbench.Set(Theme, Value{Text: existing}); err != nil {
					t.Fatal(err)
				}
			}
			want := existing
			if want == "" {
				want = "dark"
			}
			got, err := workbench.ImportMobileTheme("dark")
			if err != nil || got.Value.Text != want || !got.Overridden {
				t.Fatalf("migration got %+v, %v; want %s", got, err, want)
			}
			reopened := NewWorkbench(startSettings(t, path))
			got, err = reopened.ImportMobileTheme("light")
			if err != nil || got.Value.Text != want {
				t.Fatalf("migration did not persist: %+v, %v", got, err)
			}
			if err := reopened.Reset(Theme); err != nil {
				t.Fatal(err)
			}
			got, err = reopened.ImportMobileTheme("dark")
			if err != nil || got.Overridden || got.Value.Text != "system" {
				t.Fatalf("legacy value returned after reset: %+v, %v", got, err)
			}
		})
	}
}

func TestImportMobileThemePreservesLegacyWhenCommitFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences", "settings.json")
	service := startSettings(t, path)
	if err := os.WriteFile(filepath.Dir(path), []byte("block writes"), 0600); err != nil {
		t.Fatal(err)
	}
	workbench := NewWorkbench(service)
	if _, err := workbench.ImportMobileTheme("dark"); err == nil {
		t.Fatal("migration reported success without durable persistence")
	}
	if theme, _ := service.Get(Theme); theme.Overridden {
		t.Fatal("failed migration updated the in-memory preference")
	}
	if err := os.Remove(filepath.Dir(path)); err != nil {
		t.Fatal(err)
	}
	if theme, err := workbench.ImportMobileTheme("dark"); err != nil || theme.Value.Text != "dark" {
		t.Fatalf("migration could not be retried: %+v, %v", theme, err)
	}
}

func TestSettingsWithoutStorageExposeReadOnlyDefaults(t *testing.T) {
	workbench := NewWorkbench(startSettings(t, ""))
	snapshot, err := workbench.List()
	if err != nil || len(snapshot.Entries) == 0 {
		t.Fatalf("read-only defaults not available: %+v, %v", snapshot, err)
	}
	for name, update := range map[string]func() error{
		"set":   func() error { return workbench.Set(Theme, Value{Text: "dark"}) },
		"reset": func() error { return workbench.Reset(Theme) },
		"migration": func() error {
			_, err := workbench.ImportMobileTheme("dark")
			return err
		},
	} {
		if err := update(); err == nil {
			t.Errorf("%s unexpectedly persisted without a storage path", name)
		}
	}
}

func TestLanguagePreferencePersistenceAndRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	first := startSettings(t, path)
	if err := first.Set(ID, Theme, Value{Text: "dark"}); err != nil {
		t.Fatal(err)
	}
	if err := first.Set(ID, Language, Value{Text: "ru"}); err != nil {
		t.Fatal(err)
	}
	second := startSettings(t, path)
	if setting, err := second.Get(Language); err != nil || setting.Value.Text != "ru" || !setting.Overridden {
		t.Fatalf("unexpected persisted language: %+v, %v", setting, err)
	}
	if err := second.ResetCategory(ID, "general"); err != nil {
		t.Fatal(err)
	}
	third := startSettings(t, path)
	if setting, _ := third.Get(Language); setting.Value.Text != "system" || setting.Overridden {
		t.Fatalf("language reset did not persist: %+v", setting)
	}
	if setting, _ := third.Get(Theme); setting.Value.Text != "dark" {
		t.Fatal("language reset changed the theme")
	}
	if err := os.WriteFile(path, []byte(`{"version":1,"values":{"settings.general.language":{"text":"obsolete"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if setting, _ := startSettings(t, path).Get(Language); setting.Value.Text != "system" || setting.Overridden {
		t.Fatalf("invalid persisted language did not fall back: %+v", setting)
	}
}
