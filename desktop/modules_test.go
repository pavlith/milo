package desktop

import (
	"context"
	"log/slog"
	"testing"

	"github.com/pavlith/milo/core"
	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/services/audio"
	"github.com/pavlith/milo/services/settings"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestDesktopSettingsSurviveRestart(t *testing.T) {
	paths := core.Paths{Config: t.TempDir(), Data: t.TempDir()}
	start := func() (*Host, *settings.Workbench, *audio.Workbench) {
		t.Helper()
		host := &Host{}
		services, err := host.configureModules(paths, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		if err := host.ServiceStartup(t.Context(), application.ServiceOptions{}); err != nil {
			t.Fatal(err)
		}
		var prefs *settings.Workbench
		var sound *audio.Workbench
		for _, service := range services {
			switch instance := service.Instance().(type) {
			case *settings.Workbench:
				prefs = instance
			case *audio.Workbench:
				sound = instance
			}
		}
		if prefs == nil || sound == nil {
			t.Fatal("missing desktop settings services")
		}
		return host, prefs, sound
	}
	first, prefs, sound := start()
	values := map[string]settings.Value{
		settings.Language: {Text: "ru"}, settings.Toasts: settings.Flag(false),
		settings.EditorStatus: settings.Flag(false),
	}
	for id, value := range values {
		if err := prefs.Set(id, value); err != nil {
			t.Fatal(err)
		}
	}
	config := sound.Preferences()
	config.Volume, config.Rate, config.Language = 0.4, 1.5, "ru"
	config.Input, config.Output, config.AutoSpeak = "mic", "headphones", true
	if err := sound.SavePreferences(config); err != nil {
		t.Fatal(err)
	}
	if err := first.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
	second, prefs, sound := start()
	defer func() {
		if err := second.ServiceShutdown(); err != nil {
			t.Error(err)
		}
	}()
	snapshot, err := prefs.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range snapshot.Entries {
		if want, ok := values[entry.Schema.ID]; ok {
			if !entry.Overridden || entry.Value.Text != want.Text || (want.Enabled != nil && (entry.Value.Enabled == nil || *entry.Value.Enabled != *want.Enabled)) {
				t.Errorf("setting %s was not restored", entry.Schema.ID)
			}
			delete(values, entry.Schema.ID)
		}
	}
	if len(values) != 0 {
		t.Errorf("missing settings: %v", values)
	}
	if got := sound.Preferences(); got != config {
		t.Errorf("audio configuration changed across restart: %+v", got)
	}
}

func TestHostRunsBuiltinModulesAndOwnerDisposers(t *testing.T) {
	host := &Host{}
	services, err := host.configureModules(core.Paths{Config: t.TempDir(), Data: t.TempDir()}, slog.New(slog.DiscardHandler))
	if err != nil || len(services) != 11 {
		t.Fatalf("configure host: %d services, %v", len(services), err)
	}
	disposed := false
	if err := host.modules.Register(lifecycle.Definition{
		ID: "test.owner", Dependencies: []string{"task"},
		Start: func(_ context.Context, scope *lifecycle.Scope) error {
			return scope.Add(func(context.Context) error {
				task, _ := host.modules.Lookup("task")
				if task.State != lifecycle.Running {
					t.Error("task dependency stopped before its owner cleaned up")
				}
				disposed = true
				return nil
			})
		},
		Stop: func(context.Context) error { return nil },
	}); err != nil {
		t.Fatal(err)
	}
	if err := host.ServiceStartup(t.Context(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"settings", "logger", "notify", "task", "action", "search", "graph", "data", "audio", "plugins", "test.owner"} {
		if entry, ok := host.modules.Lookup(id); !ok || entry.State != lifecycle.Running {
			t.Fatalf("module %s did not start: %+v", id, entry)
		}
	}
	if err := host.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
	if !disposed {
		t.Fatal("owner disposer was not called")
	}
	for _, entry := range host.modules.Inventory() {
		if entry.State != lifecycle.Stopped {
			t.Fatalf("module %s did not stop: %s", entry.ID, entry.State)
		}
	}
}
