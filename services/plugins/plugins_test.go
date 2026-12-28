package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pavlith/milo/core/lifecycle"
	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/action"
	"github.com/pavlith/milo/services/logger"
	"github.com/pavlith/milo/services/notify"
	"github.com/pavlith/milo/services/search"
	"github.com/pavlith/milo/services/settings"
	"github.com/pavlith/milo/services/task"
)

const fixture = "fixture.plugin"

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
			Integrations: map[string]func(context.Context, json.RawMessage) (protocol.IntegrationResult, error){
				fixture + ".lookup": func(context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
					return protocol.IntegrationResult{Value: json.RawMessage(`"standalone"`)}, nil
				},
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

func TestMovableViewPlacement(t *testing.T) {
	m := basicManifest()
	activity := protocol.Entry{ID: fixture + ".activity", Title: "Activity"}
	m.Contributes.Activities = []protocol.Entry{activity}
	view := protocol.View{
		Entry:  protocol.Entry{ID: fixture + ".sidebar", Title: "Sidebar"},
		Region: "primary", Activity: activity.ID, Movable: true,
	}
	m.Contributes.Views = []protocol.View{view}
	if err := validateManifest(m, "linux-amd64"); err != nil {
		t.Fatal(err)
	}
	for _, placement := range []protocol.View{
		{Entry: view.Entry, Region: "secondary", Movable: true},
		{Entry: view.Entry, Region: "primary", Activity: "foreign.activity", Movable: true},
		{Entry: view.Entry, Region: "primary", Movable: true},
	} {
		m.Contributes.Views = []protocol.View{placement}
		if err := validateManifest(m, "linux-amd64"); err == nil {
			t.Fatalf("invalid movable view accepted: %+v", placement)
		}
	}
}

func TestNavigationViewValidatesOwnedEditorActions(t *testing.T) {
	m := basicManifest()
	m.Permissions = []string{"action.register"}
	activity := protocol.Entry{ID: fixture + ".activity", Title: "Activity"}
	editor := protocol.Entry{ID: fixture + ".editor", Title: "Editor"}
	open := protocol.Entry{ID: fixture + ".open", Title: "Open"}
	m.Contributes.Activities = []protocol.Entry{activity}
	m.Contributes.Editors = []protocol.Editor{{Entry: editor, Resource: true}}
	m.Contributes.Actions = []protocol.Action{{Entry: open, Editor: editor.ID, AcceptsArguments: true}}
	view := protocol.View{
		Entry:    protocol.Entry{ID: fixture + ".sidebar", Title: "Sidebar"},
		Activity: activity.ID, Region: "primary",
		Navigation: &protocol.ViewNavigation{Action: open.ID, Resource: "root"},
	}
	m.Contributes.Views = []protocol.View{view}
	if err := validateManifest(m, "linux-amd64"); err != nil {
		t.Fatal(err)
	}

	for name, modify := range map[string]func(*protocol.View){
		"foreign action":           func(view *protocol.View) { view.Navigation.Action = "other.owner.open" },
		"missing resource":         func(view *protocol.View) { view.Navigation.Resource = "" },
		"resource over byte limit": func(view *protocol.View) { view.Navigation.Resource = strings.Repeat("ё", 257) },
		"movable action row":       func(view *protocol.View) { view.Movable = true },
		"secondary":                func(view *protocol.View) { view.Region = "secondary"; view.Activity = "" },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := view
			nav := *view.Navigation
			candidate.Navigation = &nav
			modify(&candidate)
			m.Contributes.Views[0] = candidate
			if err := validateManifest(m, "linux-amd64"); err == nil {
				t.Fatal("invalid navigation accepted")
			}
		})
	}
}

func TestSettingsPageValidation(t *testing.T) {
	m := basicManifest()
	sections := []protocol.SettingsSection{{ID: "account", Title: "Account"}}
	page := protocol.Entry{ID: fixture + ".settings", Title: "Settings", Icon: "mail", SettingsSections: &sections}
	m.Contributes.SettingsPages = []protocol.Entry{page}
	if err := validateManifest(m, "linux-amd64"); err != nil {
		t.Fatal(err)
	}
	for name, modify := range map[string]func(*protocol.Manifest){
		"duplicate across kinds": func(m *protocol.Manifest) { m.Contributes.Panels = []protocol.Entry{page} },
		"foreign page": func(m *protocol.Manifest) {
			m.Contributes.SettingsPages = []protocol.Entry{{ID: "other.owner.settings", Title: "Settings"}}
		},
		"missing frontend": func(m *protocol.Manifest) {
			m.Entrypoints = protocol.EntryPoints{Backend: map[string]string{"linux-amd64": "backend"}}
		},
		"duplicate section": func(m *protocol.Manifest) {
			duplicate := page
			duplicate.SettingsSections = &[]protocol.SettingsSection{sections[0], sections[0]}
			m.Contributes.SettingsPages = []protocol.Entry{duplicate}
		},
		"missing section translation": func(m *protocol.Manifest) {
			missing := page
			missing.SettingsSections = &[]protocol.SettingsSection{{ID: "account", Title: "Account", TitleKey: "unknown.key"}}
			m.Contributes.SettingsPages = []protocol.Entry{missing}
		},
	} {
		t.Run(name, func(t *testing.T) {
			candidate := m
			modify(&candidate)
			if err := validateManifest(candidate, "linux-amd64"); err == nil {
				t.Fatal("invalid settings page accepted")
			}
		})
	}
}

func TestResourceEditorOpening(t *testing.T) {
	h, _ := newTestHost(t)
	m := basicManifest()
	m.Permissions = []string{"action.register", "action.invoke"}
	singleton := protocol.Entry{ID: fixture + ".inbox", Title: "Inbox"}
	resource := protocol.Entry{ID: fixture + ".message", Title: "Message"}
	open := protocol.Entry{ID: fixture + ".open", Title: "Open message"}
	dialog := protocol.Entry{ID: fixture + ".peek", Title: "Peek"}
	openDialog := protocol.Entry{ID: fixture + ".open-peek", Title: "Open peek"}
	m.Contributes.SettingsPages = []protocol.Entry{{ID: fixture + ".settings", Title: "Settings"}}
	m.Contributes.Editors = []protocol.Editor{{Entry: singleton}, {Entry: resource, Resource: true}}
	m.Contributes.Actions = []protocol.Action{{Entry: open, Editor: resource.ID}}
	if err := validateManifest(m, "linux-amd64"); err == nil {
		t.Fatal("resource editor action without arguments accepted")
	}
	m.Contributes.Actions[0].AcceptsArguments = true
	m.Contributes.Actions[0].Editor = singleton.ID
	if err := validateManifest(m, "linux-amd64"); err == nil {
		t.Fatal("singleton editor action with arguments accepted")
	}
	m.Contributes.Actions[0].Editor = resource.ID
	m.Contributes.Dialogs = []protocol.Dialog{{Entry: dialog, Resource: true, ReuseEditor: resource.ID}}
	m.Contributes.Actions = append(m.Contributes.Actions, protocol.Action{
		Entry: openDialog, Dialog: dialog.ID, AcceptsArguments: true,
	})
	if err := h.install(writeFixture(t, m)); err != nil {
		t.Fatal(err)
	}
	w := NewWorkbench(h)
	lease, err := w.Prepare(t.Context(), fixture)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Commit(t.Context(), fixture, lease.Session); err != nil {
		t.Fatal(err)
	}
	check := func(method string, ref protocol.Reference, code int) {
		t.Helper()
		payload, err := json.Marshal(ref)
		if err != nil {
			t.Fatal(err)
		}
		reply := w.Call(t.Context(), fixture, lease.Session, method, string(payload))
		if code == 0 && reply.Error == nil && reply.JSON == "true" {
			return
		}
		if reply.Error == nil || reply.Error.Code != code {
			t.Fatalf("%s %s: wanted code %d, got %+v", method, payload, code, reply)
		}
	}
	args := map[string]string{"resource": "inbox/1"}
	check("action.invoke", protocol.Reference{ID: open.ID, Args: args}, 0)
	anchored := map[string]string{"resource": "inbox/1", "anchor": "block-1"}
	check("action.invoke", protocol.Reference{ID: open.ID, Args: anchored}, 0)
	check("action.invoke", protocol.Reference{ID: openDialog.ID, Args: anchored}, 0)
	check("surface.open", protocol.Reference{ID: resource.ID, Args: anchored}, protocol.InvalidArguments)
	check("surface.open", protocol.Reference{ID: dialog.ID, Args: anchored}, protocol.InvalidArguments)
	for _, bad := range []string{"", "bad\nanchor", strings.Repeat("é", 129)} {
		check("action.invoke", protocol.Reference{ID: open.ID, Args: map[string]string{"resource": "inbox/1", "anchor": bad}}, protocol.PermissionDenied)
		check("action.invoke", protocol.Reference{ID: openDialog.ID, Args: map[string]string{"resource": "inbox/1", "anchor": bad}}, protocol.PermissionDenied)
	}
	check("action.invoke", protocol.Reference{ID: open.ID}, protocol.PermissionDenied)
	check("surface.open", protocol.Reference{ID: resource.ID, Args: args}, 0)
	check("surface.open", protocol.Reference{ID: dialog.ID, Args: args}, 0)
	check("surface.open", protocol.Reference{ID: resource.ID}, protocol.InvalidArguments)
	check("surface.open", protocol.Reference{ID: resource.ID, Args: map[string]string{"resource": ""}}, protocol.InvalidArguments)
	check("surface.open", protocol.Reference{ID: resource.ID, Args: map[string]string{"resource": strings.Repeat("é", 257)}}, protocol.InvalidArguments)
	check("surface.open", protocol.Reference{ID: singleton.ID}, 0)
	check("surface.open", protocol.Reference{ID: singleton.ID, Args: args}, protocol.InvalidArguments)
	check("surface.open", protocol.Reference{ID: "other.owner.message", Args: args}, protocol.InvalidArguments)
	check("settings.open", protocol.Reference{ID: fixture + ".settings"}, 0)
	check("settings.open", protocol.Reference{ID: fixture + ".settings", Args: map[string]string{"section": "accounts"}}, 0)
	check("settings.open", protocol.Reference{ID: fixture + ".settings", Args: map[string]string{"section": "../general"}}, protocol.InvalidArguments)
	check("settings.open", protocol.Reference{ID: fixture + ".unregistered"}, protocol.PermissionDenied)
	check("settings.open", protocol.Reference{ID: "other.owner.settings"}, protocol.InvalidArguments)
	check("settings.open", protocol.Reference{ID: fixture + ".settings", Args: args}, protocol.InvalidArguments)
	w.Deactivate(fixture, lease.Session)
	check("settings.open", protocol.Reference{ID: fixture + ".settings"}, protocol.Unavailable)
	check("surface.open", protocol.Reference{ID: resource.ID, Args: args}, protocol.Unavailable)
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
		t.Fatal("uninstalled an active plugin")
	}
	w.Deactivate(fixture, a.Session)
	if err := w.Uninstall(fixture); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(data); err != nil || string(got) != "value" {
		t.Fatalf("plugin data was removed: %q, %v", got, err)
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
	return testHost(t, func(dir string, services Services) *Host { return New(dir, services, nil) })
}

func testHost(t *testing.T, construct func(string, Services) *Host) (*Host, Services) {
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
	h := construct(dir, svcs)
	manager := lifecycle.NewManager(log)
	definitions := []lifecycle.Definition{preferences.Definition(), logs.Definition(preferences),
		inbox.Definition(), tasks.Definition(), actions.Definition(), searches.Definition(), h.Definition()}
	if h.services.Data != nil {
		definitions = append(definitions, h.services.Data.Definition())
	}
	if h.services.Knowledge != nil {
		definitions = append(definitions, h.services.Knowledge.Definition())
	}
	for _, def := range definitions {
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
