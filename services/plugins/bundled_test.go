package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/action"
)

func testBundle() Bundle {
	return Bundle{
		Manifest:   protocol.Manifest{ID: fixture, Name: "Fixture", Version: "1.0.0", APIVersion: protocol.Version},
		BundleInfo: BundleInfo{Description: "Built into the test host", Platforms: []string{"android-arm64"}},
		Backend:    func() milo.Handler { return milo.Handler{} },
	}
}

func TestBundledRegistration(t *testing.T) {
	for name, modify := range map[string]func(*Bundle){
		"unsupported permissions": func(b *Bundle) { b.Manifest.Permissions = []string{"files.read-all"} },
		"unsupported UI":          func(b *Bundle) { b.Manifest.Entrypoints.Frontend = "external.html" },
		"unsupported API":         func(b *Bundle) { b.Manifest.APIVersion = "2" },
		"unsupported platform":    func(b *Bundle) { b.Platforms = []string{"linux-amd64"} },
	} {
		t.Run(name, func(t *testing.T) {
			bundle := testBundle()
			modify(&bundle)
			if _, err := newBundled(t.TempDir(), Services{}, nil, "android-arm64", []Bundle{bundle}); err == nil {
				t.Fatal("invalid bundle accepted")
			}
		})
	}
	bundle := testBundle()
	if _, err := newBundled(t.TempDir(), Services{}, nil, "android-arm64", []Bundle{bundle, bundle}); err == nil {
		t.Fatal("duplicate bundle accepted")
	}
	host, err := newBundled(t.TempDir(), Services{}, nil, "android-amd64", []Bundle{bundle})
	if err != nil {
		t.Fatal(err)
	}
	items, err := host.list()
	if err != nil || len(items) != 1 || items[0].State != "incompatible" || items[0].Bundle == nil {
		t.Fatalf("unexpected bundle catalog: %+v, %v", items, err)
	}
	if host.install(t.TempDir()) == nil || host.uninstall(bundle.Manifest.ID) == nil {
		t.Fatal("dynamic package operation enabled for bundled plugins")
	}
}

func TestBundledRollbackAndOwnerCleanup(t *testing.T) {
	runID, searchID, taskID := fixture+".run", fixture+".search", fixture+".task"
	bundle := testBundle()
	bundle.Manifest.Permissions = []string{"action.register", "search.register", "task.run"}
	bundle.Manifest.Contributes.Actions = []protocol.Action{{Entry: protocol.Entry{ID: runID, Title: "Run"}}}
	bundle.Manifest.Contributes.SearchProviders = []protocol.SearchProvider{{Entry: protocol.Entry{ID: searchID, Title: "Search"}}}
	cancelAction, cancelTask := make(chan struct{}), make(chan struct{})
	startedAction, startedTask := make(chan struct{}), make(chan struct{})
	fail, stops := true, 0
	var dataDir string
	bundle.Backend = func() milo.Handler {
		var client *milo.Client
		return milo.Handler{
			Activate: func(ctx context.Context, api *milo.Client, init protocol.Init) error {
				client, dataDir = api, init.DataDir
				if err := api.Log(ctx, "info", "denied"); err == nil {
					return errors.New("ungranted capability")
				}
				if fail {
					return errors.New("fixture activation error")
				}
				return os.WriteFile(filepath.Join(init.DataDir, "data"), []byte("private"), 0600)
			},
			Deactivate: func(context.Context) error { stops++; return nil },
			Actions: map[string]func(context.Context, map[string]string) error{
				runID: func(ctx context.Context, _ map[string]string) error {
					if _, err := client.RunTask(ctx, protocol.Task{ID: taskID, Title: "Task"}); err != nil {
						return err
					}
					close(startedAction)
					<-ctx.Done()
					close(cancelAction)
					return ctx.Err()
				},
			},
			Search: map[string]func(context.Context, protocol.Query) ([]protocol.Result, error){
				searchID: func(context.Context, protocol.Query) ([]protocol.Result, error) {
					return []protocol.Result{{ID: "match", Title: "Match", Action: &protocol.Reference{ID: runID}}}, nil
				},
			},
			Tasks: map[string]func(context.Context) error{
				taskID: func(ctx context.Context) error {
					close(startedTask)
					<-ctx.Done()
					close(cancelTask)
					return ctx.Err()
				},
			},
		}
	}
	host, services := testHost(t, func(dir string, services Services) *Host {
		h, err := newBundled(dir, services, nil, "android-arm64", []Bundle{bundle})
		if err != nil {
			t.Fatal(err)
		}
		return h
	})
	w := NewWorkbench(host)
	prepare := func() Activation {
		t.Helper()
		activation, err := w.Prepare(t.Context(), fixture)
		if err != nil {
			t.Fatal(err)
		}
		return activation
	}
	checkClean := func() {
		t.Helper()
		if _, ok := services.Actions.Lookup(runID); ok {
			t.Fatal("action survived cleanup")
		}
		if _, ok := services.Search.Lookup(searchID); ok {
			t.Fatal("provider survived cleanup")
		}
	}
	lease := prepare()
	if err := w.Commit(t.Context(), fixture, lease.Session); err == nil {
		t.Fatal("failed activation committed")
	}
	checkClean()
	items, err := w.List()
	if err != nil || len(items) != 1 || !strings.Contains(items[0].Diagnostic, "fixture activation error") || stops != 1 {
		t.Fatalf("rollback not reported: %+v (%v), stops=%d", items, err, stops)
	}

	fail = false
	active := prepare()
	if err := w.Commit(t.Context(), fixture, active.Session); err != nil {
		t.Fatal(err)
	}
	results, err := services.Search.Query(t.Context(), searchID, "hello", 2)
	if err != nil || len(results) != 1 || results[0].Action == nil || results[0].Action.ID != runID {
		t.Fatalf("unexpected search results: %+v, %v", results, err)
	}
	go func() { _ = services.Actions.Invoke(t.Context(), action.Reference{ID: runID}, fixture, nil) }()
	wait := func(ch <-chan struct{}) {
		t.Helper()
		select {
		case <-ch:
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for operation")
		}
	}
	wait(startedAction)
	wait(startedTask)
	w.Deactivate(fixture, lease.Session)
	if _, err := w.Active(fixture); err != nil {
		t.Fatalf("older session deactivated the current bundle: %v", err)
	}
	w.Deactivate(fixture, active.Session)
	wait(cancelAction)
	wait(cancelTask)
	checkClean()
	if got, err := os.ReadFile(filepath.Join(dataDir, "data")); err != nil || string(got) != "private" {
		t.Fatalf("private data was lost: %q, %v", got, err)
	}
	if dataDir != filepath.Join(host.data, fixture) || stops != 2 {
		t.Fatalf("unexpected data dir or cleanup: %s (%d stops)", dataDir, stops)
	}
}

func TestBundledDataQuery(t *testing.T) {
	bundle := testBundle()
	bundle.Manifest.Permissions = []string{"data.query"}
	bundle.Backend = func() milo.Handler {
		return milo.Handler{Data: map[string]func(context.Context, json.RawMessage) (any, error){
			fixture + ".read": func(context.Context, json.RawMessage) (any, error) {
				return map[string]int{"count": 2}, nil
			},
		}}
	}
	host, _ := testHost(t, func(dir string, services Services) *Host {
		h, err := newBundled(dir, services, nil, "android-arm64", []Bundle{bundle})
		if err != nil {
			t.Fatal(err)
		}
		return h
	})
	w := NewWorkbench(host)
	lease, err := w.Prepare(t.Context(), fixture)
	if err != nil {
		t.Fatal(err)
	}
	payload := `{"id":"` + fixture + `.read","input":{}}`
	assertCode := func(reply Reply, code int) {
		t.Helper()
		if reply.Error == nil || reply.Error.Code != code {
			t.Fatalf("wanted %d: %+v", code, reply)
		}
	}
	assertCode(w.Call(t.Context(), fixture, lease.Session, "data.query", payload), protocol.Unavailable)
	if err := w.Commit(t.Context(), fixture, lease.Session); err != nil {
		t.Fatal(err)
	}
	reply := w.Call(t.Context(), fixture, lease.Session, "data.query", payload)
	if reply.Error != nil || reply.JSON != `{"count":2}` {
		t.Fatalf("data query: %+v", reply)
	}
	assertCode(w.Call(t.Context(), fixture, lease.Session, "data.query", `{"id":"other.owner.read","input":{}}`), protocol.PermissionDenied)
	assertCode(w.Call(t.Context(), fixture, lease.Session, "data.query", `{"id":"`+fixture+`.read","input":[]}`), protocol.InvalidArguments)
	if _, failure := host.call(t.Context(), host.find(fixture, lease.Session), false, "data.query", json.RawMessage(payload)); failure == nil || failure.Code != protocol.PermissionDenied {
		t.Fatal("backend could call UI-only data query")
	}
	w.Deactivate(fixture, lease.Session)
	assertCode(w.Call(t.Context(), fixture, lease.Session, "data.query", payload), protocol.Unavailable)
}

func TestLinkedBackendActivation(t *testing.T) {
	m := protocol.Manifest{ID: fixture, Name: "Linked", Version: "1.0.0", APIVersion: protocol.Version, Entrypoints: protocol.EntryPoints{Host: "fixture.v1", Frontend: "ui.html"}, Permissions: []string{"data.query"}}
	h, _ := testHost(t, func(dir string, services Services) *Host {
		services.Linked = map[string]LinkedBackend{fixture: {Entrypoint: m.Entrypoints.Host, Backend: func() milo.Handler { return milo.Handler{} }}}
		return New(dir, services, nil)
	})
	foreign := m
	foreign.ID = "fixture.foreign"
	if err := h.install(writeFixture(t, foreign)); err == nil {
		t.Fatal("untrusted backend accepted")
	}
	external := m
	external.Entrypoints.Host = ""
	external.Permissions = nil
	if err := h.install(writeFixture(t, external)); err == nil {
		t.Fatal("host backend bypassed")
	}
	if err := h.install(writeFixture(t, m)); err != nil {
		t.Fatal(err)
	}
	w := NewWorkbench(h)
	token := startPlugin(t, w, m.ID)
	if _, ok := h.find(m.ID, token).backend.(*bundledBackend); !ok {
		t.Fatal("host backend missing")
	}
	w.Deactivate(m.ID, token)
	startPlugin(t, w, m.ID)
}
