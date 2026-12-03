package mobile

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/services/settings"
	"github.com/pavlith/milo/services/system"
	"github.com/pavlith/milo/services/task"
)

func TestPrivatePathsAndSystemPersistence(t *testing.T) {
	for _, path := range []string{"", ".", "files", "/"} {
		if _, err := PrivatePaths(path); err == nil {
			t.Fatalf("accepted unavailable path %q", path)
		}
	}
	root := t.TempDir()
	paths, err := PrivatePaths(root)
	if err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{"config": paths.Config, "data": paths.Data, "cache": paths.Cache} {
		if path != filepath.Join(root, "milo", name) {
			t.Fatalf("%s escaped the private files directory: %s", name, path)
		}
	}
	start := func() *system.Modules {
		t.Helper()
		graph, err := system.New(paths, slog.New(slog.DiscardHandler), func(string, any) {})
		if err != nil {
			t.Fatal(err)
		}
		if err := graph.Manager.Start(t.Context()); err != nil {
			t.Fatal(err)
		}
		return graph
	}
	graph := start()
	var ids []string
	for _, entry := range graph.Manager.Inventory() {
		if entry.State != lifecycle.Running {
			t.Fatalf("%s did not start: %s", entry.ID, entry.State)
		}
		ids = append(ids, entry.ID)
	}
	if want := []string{"action", "logger", "notify", "search", "settings", "task"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("mobile inventory = %v, want %v", ids, want)
	}
	if err := settings.NewWorkbench(graph.Settings).Set(settings.Theme, settings.Value{Text: "dark"}); err != nil {
		t.Fatal(err)
	}
	if err := graph.Manager.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
	reopened := start()
	t.Cleanup(func() { _ = reopened.Manager.Shutdown(context.Background()) })
	theme, err := reopened.Settings.Get(settings.Theme)
	if err != nil || theme.Value.Text != "dark" || !theme.Overridden {
		t.Fatalf("theme was not persisted: %+v, %v", theme, err)
	}
}

func TestSystemShutdownCancelsOwnedRun(t *testing.T) {
	paths, _ := PrivatePaths(t.TempDir())
	graph, err := system.New(paths, slog.New(slog.DiscardHandler), func(string, any) {})
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	ran := make(chan struct{})
	if err := graph.Manager.Register(lifecycle.Definition{
		ID: "test.owner", Dependencies: []string{"task"},
		Start: func(_ context.Context, scope *lifecycle.Scope) error {
			owner, err := graph.Tasks.AttachOwner(scope, "test.owner")
			if err != nil {
				return err
			}
			_, err = owner.Start(task.Options{ID: "work", Title: "Fixture", Cancellable: true}, func(ctx context.Context, _ task.Report) error {
				close(started)
				<-ctx.Done()
				close(ran)
				return ctx.Err()
			})
			return err
		},
		Stop: func(context.Context) error { return nil },
	}); err != nil {
		t.Fatal(err)
	}
	if err := graph.Manager.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("task did not enter its operation")
	}
	if err := graph.Manager.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ran:
	default:
		t.Fatal("shutdown did not join the cancelled run")
	}
	if len(graph.Actions.List()) != 0 || len(graph.Search.List()) != 0 {
		t.Fatal("shutdown retained system contributions")
	}
}

func TestSystemRollsBackOnSettingsStartupFailure(t *testing.T) {
	paths, _ := PrivatePaths(t.TempDir())
	if err := os.MkdirAll(filepath.Join(paths.Config, "settings.json"), 0700); err != nil {
		t.Fatal(err)
	}
	graph, err := system.New(paths, slog.New(slog.DiscardHandler), func(string, any) {})
	if err != nil {
		t.Fatal(err)
	}
	if err := graph.Manager.Start(t.Context()); err == nil {
		t.Fatal("startup succeeded with an unreadable settings file")
	}
	action, _ := graph.Manager.Lookup("action")
	if action.State != lifecycle.Stopped {
		t.Fatalf("startup did not roll back Action: %+v", action)
	}
	if _, err := graph.Settings.List(); err == nil || len(graph.Actions.List()) != 0 {
		t.Fatal("the failed startup left services or actions available")
	}
}
