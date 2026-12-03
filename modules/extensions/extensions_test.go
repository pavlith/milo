package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
	"milo.local/platform/core/module"
	"milo.local/platform/modules/action"
	"milo.local/platform/modules/logger"
	"milo.local/platform/modules/notify"
	"milo.local/platform/modules/search"
	"milo.local/platform/modules/settings"
	"milo.local/platform/modules/task"
)

const fixture = "fixture.extension"

func TestMain(m *testing.M) {
	switch filepath.Base(os.Args[0]) {
	case "fixture-malformed":
		_, _ = os.Stdout.WriteString("malformed frame\n")
		return
	case "fixture-failed-activation", "fixture-backend":
		err := milo.Serve(context.Background(), milo.Handler{
			Activate: func(ctx context.Context, client *milo.Client, init protocol.Init) error {
				if filepath.Base(os.Args[0]) == "fixture-failed-activation" {
					return errors.New("fixture failure")
				}
				if err := os.WriteFile(filepath.Join(init.DataDir, "retained"), []byte("fixture"), 0600); err != nil {
					return err
				}
				_, err := client.Notify(ctx, protocol.Notification{Title: "Fixture activated"})
				return err
			},
			Actions: map[string]func(context.Context, map[string]string) error{
				fixture + ".crash": func(context.Context, map[string]string) error {
					os.Exit(7)
					return nil
				},
			},
		})
		if err != nil {
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

func basicManifest() protocol.Manifest {
	return protocol.Manifest{
		ID: fixture, Name: "Fixture", Version: "0.1.0", APIVersion: "1",
		Entrypoints: protocol.EntryPoints{Frontend: "ui.html"},
	}
}

func TestManifestValidation(t *testing.T) {
	m := basicManifest()
	if err := validateManifest(m, "linux-amd64"); err != nil {
		t.Fatal(err)
	}
	tests := map[string]func(*protocol.Manifest){
		"API mismatch":       func(m *protocol.Manifest) { m.APIVersion = "2" },
		"traversal":          func(m *protocol.Manifest) { m.Entrypoints.Frontend = "../escape.html" },
		"unknown permission": func(m *protocol.Manifest) { m.Permissions = []string{"files.read-all"} },
		"unsupported target": func(m *protocol.Manifest) { m.Entrypoints.Backend = map[string]string{"windows-amd64": "backend"} },
		"duplicate ID": func(m *protocol.Manifest) {
			item := protocol.Entry{ID: fixture + ".same", Title: "Same"}
			m.Contributes.Activities = []protocol.Entry{item}
			m.Contributes.Panels = []protocol.Entry{item}
		},
		"foreign action": func(m *protocol.Manifest) {
			m.Contributes.Menus = []protocol.Menu{{
				Entry: protocol.Entry{ID: fixture + ".menu"}, Kind: "item",
				Parent: "milo.workbench.file", Action: "milo.workbench.quit",
			}}
		},
		"missing grant": func(m *protocol.Manifest) {
			m.Entrypoints.Backend = map[string]string{"linux-amd64": "backend"}
			m.Contributes.Actions = []protocol.Action{{Entry: protocol.Entry{ID: fixture + ".run", Title: "Run"}}}
		},
	}
	for name, modify := range tests {
		t.Run(name, func(t *testing.T) {
			m := basicManifest()
			modify(&m)
			if err := validateManifest(m, "linux-amd64"); err == nil {
				t.Fatal("invalid manifest accepted")
			}
		})
	}
	dir := writeFixture(t, m)
	if err := os.Symlink(filepath.Join(t.TempDir(), "outside"), filepath.Join(dir, "escape")); err != nil {
		t.Fatal(err)
	}
	if err := copyPackage(dir, t.TempDir()); err == nil {
		t.Fatal("symlink accepted")
	}
}

func TestProtocolCancellationAndMalformedFrame(t *testing.T) {
	clientStream, serverStream := net.Pipe()
	t.Cleanup(func() { _ = clientStream.Close(); _ = serverStream.Close() })
	entered := make(chan struct{})
	cancelled := make(chan struct{})
	server := protocol.NewPeer(t.Context(), serverStream, serverStream, func(ctx context.Context, method string, data json.RawMessage) (any, *protocol.Error) {
		if method == "block" {
			close(entered)
			<-ctx.Done()
			close(cancelled)
		}
		return "ok", nil
	})
	client := protocol.NewPeer(t.Context(), clientStream, clientStream, nil)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	finished := make(chan error, 1)
	go func() { finished <- client.Call(ctx, "block", nil, nil) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("RPC handler did not start")
	}
	cancel()
	if err := <-finished; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("handler did not receive cancellation")
	}
	var reply string
	if err := client.Call(t.Context(), "ping", nil, &reply); err != nil || reply != "ok" {
		t.Fatalf("peer did not survive cancellation: %q, %v", reply, err)
	}
	if _, err := io.WriteString(clientStream, "{\"jsonrpc\":\"1.0\",\"id\":8}\n"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-server.Done():
		if server.Err() == nil {
			t.Fatal("missing framing diagnostic")
		}
	case <-time.After(time.Second):
		t.Fatal("peer accepted a malformed frame")
	}
}

func TestSessionPermissionsAndDataRetention(t *testing.T) {
	h, svcs := newTestHost(t)
	m := basicManifest()
	m.Permissions = []string{"notify.publish"}
	if err := h.install(writeFixture(t, m)); err != nil {
		t.Fatal(err)
	}
	w := NewWorkbench(h)
	a, err := w.Prepare(t.Context(), fixture)
	if err != nil {
		t.Fatal(err)
	}
	if reply := w.Call(t.Context(), fixture, a.Session, "notify.publish", `{"title":"Early"}`); reply.Error.Code != protocol.Unavailable {
		t.Fatalf("inactive activation can publish: %+v", reply)
	}
	if err := w.Commit(t.Context(), fixture, a.Session); err != nil {
		t.Fatal(err)
	}
	for _, req := range []struct {
		method, token, payload string
		code                   int
	}{
		{"logger.write", a.Session, `{"message":"Denied"}`, protocol.PermissionDenied},
		{"notify.publish", "forged-token", `{"title":"Denied"}`, protocol.Unavailable},
		{"notify.publish", a.Session, `{"title":"Foreign","actions":[{"id":"milo.workbench.quit"}]}`, protocol.PermissionDenied},
		{"notify.publish", a.Session, `{"title":"Spoofed","owner":"logger"}`, protocol.InvalidArguments},
	} {
		reply := w.Call(t.Context(), fixture, req.token, req.method, req.payload)
		if reply.Error == nil || reply.Error.Code != req.code {
			t.Errorf("%s: %+v", req.method, reply)
		}
	}
	reply := w.Call(t.Context(), fixture, a.Session, "notify.publish", `{"title":"Published"}`)
	if items := svcs.Notify.List().Items; reply.Error != nil || len(items) != 1 || items[0].Owner != fixture {
		t.Fatalf("owner was not derived from session: %+v, %+v", reply, items)
	}
	data := filepath.Join(h.data, fixture, "retained")
	if err := os.WriteFile(data, []byte("value"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := w.Uninstall(fixture); err == nil {
		t.Fatal("uninstalled an active extension")
	}
	w.Deactivate(fixture, a.Session)
	if err := w.Uninstall(fixture); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(data); err != nil || string(got) != "value" {
		t.Fatalf("extension data was removed: %q, %v", got, err)
	}
}

func TestSubprocessFailureRollsBackRegistrations(t *testing.T) {
	if !strings.HasPrefix(currentPlatform(), "linux-") {
		t.Skip("requires Linux subprocess supervision")
	}
	for _, backend := range []string{"fixture-backend", "fixture-failed-activation", "fixture-malformed"} {
		t.Run(backend, func(t *testing.T) {
			h, svcs := newTestHost(t)
			m := basicManifest()
			m.Entrypoints.Backend = map[string]string{currentPlatform(): backend}
			m.Permissions = []string{"action.register", "notify.publish", "search.register"}
			run := fixture + ".crash"
			m.Contributes.Actions = []protocol.Action{{Entry: protocol.Entry{ID: run, Title: "Crash"}}}
			m.Contributes.SearchProviders = []protocol.SearchProvider{{Entry: protocol.Entry{
				ID: fixture + ".search", Title: "Search",
			}}}
			if err := h.install(writeFixture(t, m)); err != nil {
				t.Fatal(err)
			}
			a, err := h.prepare(t.Context(), fixture)
			if backend == "fixture-malformed" {
				if err == nil {
					t.Fatal("invalid handshake succeeded")
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				err = h.commit(t.Context(), fixture, a.Session)
				if backend == "fixture-failed-activation" {
					if err == nil {
						t.Fatal("failed activation succeeded")
					}
				} else {
					if err != nil {
						t.Fatal(err)
					}
					if _, ok := svcs.Actions.Lookup(run); !ok {
						t.Fatal("action was not published")
					}
					if items := svcs.Notify.List().Items; len(items) != 1 || items[0].Owner != fixture {
						t.Fatalf("backend callback did not pass through owner-scoped host API: %+v", items)
					}
					if err := svcs.Actions.Invoke(t.Context(), action.Reference{ID: run}, "", nil); err == nil {
						t.Fatal("crashed action succeeded")
					}
				}
			}
			deadline := time.Now().Add(2 * time.Second)
			for {
				items, _ := h.list()
				if len(items) == 1 && items[0].State == "failed" {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("missing failed state: %+v", items)
				}
				time.Sleep(5 * time.Millisecond)
			}
			if _, ok := svcs.Actions.Lookup(run); ok {
				t.Fatal("action survived failure")
			}
			if _, ok := svcs.Search.Lookup(fixture + ".search"); ok {
				t.Fatal("search provider survived failure")
			}
		})
	}
}

func writeFixture(t *testing.T, m protocol.Manifest) string {
	t.Helper()
	dir := t.TempDir()
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ui.html"), []byte("<p>fixture</p>"), 0600); err != nil {
		t.Fatal(err)
	}
	if entry := m.Entrypoints.Backend[currentPlatform()]; entry != "" {
		binary, err := os.ReadFile(os.Args[0])
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, entry), binary, 0700); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func newTestHost(t *testing.T) (*Host, Services) {
	t.Helper()
	dir := t.TempDir()
	log := slog.New(slog.DiscardHandler)
	logs := logger.New(log.Handler(), nil)
	preferences := settings.New(filepath.Join(dir, "settings.json"), log, nil)
	inbox := notify.New(nil)
	tasks := task.New(logs, inbox, nil)
	actions := action.New(log, nil)
	searches := search.New(log, nil)
	svcs := Services{Actions: actions, Search: searches, Logger: logs, Notify: inbox, Settings: preferences, Tasks: tasks}
	h := New(dir, svcs, nil)
	manager := module.NewManager(log)
	for _, def := range []module.Definition{preferences.Definition(), logs.Definition(preferences),
		inbox.Definition(), tasks.Definition(), actions.Definition(), searches.Definition(), h.Definition()} {
		if err := manager.Register(def); err != nil {
			t.Fatal(err)
		}
	}
	if err := manager.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := manager.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	})
	return h, svcs
}
