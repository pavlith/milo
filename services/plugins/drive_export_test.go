package plugins

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"testing"

	"github.com/pavlith/milo/plugins/drive"
	driveBackend "github.com/pavlith/milo/plugins/drive/backend"
	"github.com/pavlith/milo/plugins/project"
	taskBackend "github.com/pavlith/milo/plugins/project/backend"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestDriveExportAndBundledRegistration(t *testing.T) {
	platform := BundleInfo{Platforms: []string{"android-arm64"}}
	bundles := []Bundle{
		{BundleInfo: platform, Manifest: drive.BundledManifest(), Locales: drive.Locales, Backend: driveBackend.Handler},
		{BundleInfo: platform, Manifest: task.BundledManifest(), Locales: task.Locales, Backend: taskBackend.Handler},
	}
	host, _ := testHost(t, func(dir string, services Services) *Host {
		host, err := newBundled(dir, services, nil, "android-arm64", bundles)
		if err != nil {
			t.Fatal(err)
		}
		return host
	})
	var out bytes.Buffer
	w := NewWorkbenchWithFileSave(host, func(_ context.Context, name string, write func(io.Writer) error) (bool, error) {
		if name != "notes.txt" {
			t.Errorf("unexpected filename: %q", name)
		}
		err := write(&out)
		return err == nil, err
	})
	activate := func(owner string) string {
		t.Helper()
		lease, err := w.Prepare(t.Context(), owner)
		if err != nil {
			t.Fatal(err)
		}
		if err := w.Commit(t.Context(), owner, lease.Session); err != nil {
			t.Fatal(err)
		}
		return lease.Session
	}
	token := activate(driveBackend.ID)
	taskToken := activate(taskBackend.ID)
	entryID := fmt.Sprintf("%032x", 1)
	uploadID := fmt.Sprintf("%032x", 2)
	backend := host.find(driveBackend.ID, token).backend
	for _, operation := range []struct{ name, payload string }{
		{"upload-begin", fmt.Sprintf(`{"id":%q,"entry":%q,"parent":"","name":"notes.txt","mime":"text/plain","size":5,"revision":0}`, uploadID, entryID)},
		{"upload-write", fmt.Sprintf(`{"id":%q,"offset":0,"data":"aGVsbG8="}`, uploadID)},
		{"upload-finish", fmt.Sprintf(`{"id":%q}`, uploadID)},
	} {
		if err := backend.invoke(t.Context(), protocol.Reference{ID: driveBackend.ID + "." + operation.name, Args: map[string]string{"p0": operation.payload}}); err != nil {
			t.Fatal(operation.name, err)
		}
	}
	ok, err := w.SaveFile(t.Context(), driveBackend.ID, token, entryID, driveBackend.ID+".version-file", `{"version":1}`)
	if err != nil || !ok || out.String() != "hello" {
		t.Fatalf("export: %v %v %q", ok, err, out.String())
	}
	if ok, err := w.SaveFile(t.Context(), taskBackend.ID, taskToken, entryID, driveBackend.ID+".version-file", `{"version":1}`); ok || err == nil {
		t.Fatal("non-Drive export accepted")
	}
	if ok, err := NewWorkbench(host).SaveFile(t.Context(), driveBackend.ID, token, entryID, driveBackend.ID+".version-file", `{"version":1}`); ok || err == nil {
		t.Fatal("export accepted without a native saver")
	}
	w.Deactivate(driveBackend.ID, token)
	if ok, err := w.SaveFile(t.Context(), driveBackend.ID, token, entryID, driveBackend.ID+".version-file", `{"version":1}`); ok || err == nil {
		t.Fatal("export from inactive session accepted")
	}
}

func TestTaskCatalogQueriesThroughWorkbench(t *testing.T) {
	bundle := testBundle()
	bundle.Manifest.ID = taskBackend.ID
	bundle.Manifest.Permissions = []string{"data.query"}
	bundle.Backend = taskBackend.Handler
	host, _ := testHost(t, func(dir string, services Services) *Host {
		host, err := newBundled(dir, services, nil, "android-arm64", []Bundle{bundle})
		if err != nil {
			t.Fatal(err)
		}
		return host
	})
	bridge := NewWorkbench(host)
	lease, err := bridge.Prepare(t.Context(), taskBackend.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := bridge.Commit(t.Context(), taskBackend.ID, lease.Session); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"project-catalog", "status-catalog", "label-catalog", "saved-views", "status-counts", "get-view"} {
		t.Run(query, func(t *testing.T) {
			input := "{}"
			if query == "get-view" {
				input = `{"id":"00000000000000000000000000000001"}`
			}
			payload := fmt.Sprintf(`{"id":%q,"input":%s}`, taskBackend.ID+"."+query, input)
			if response := bridge.Call(t.Context(), taskBackend.ID, lease.Session, "data.query", payload); response.Error != nil {
				t.Fatal(response.Error)
			}
		})
	}
}
