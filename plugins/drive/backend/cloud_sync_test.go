package backend

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCloudIdentityRecoversDisplacedPath(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()
	y := &yandexProvider{store: store, token: oauthToken{Account: "account"}}
	old := "disk:/old.txt"
	next := "disk:/new.txt"
	legacy, err := y.pathIDs(ctx, []string{old})
	must(t, err)
	observe := func(value, remote string) string {
		ids, err := y.observeResources(ctx, []remoteResource{{Path: value, ResourceID: remote, Type: "file"}}, []string{value})
		must(t, err)
		return ids[value]
	}
	first := observe(old, "remote-a")
	if first != legacy[old] {
		t.Fatal("legacy ID changed")
	}
	second := observe(old, "remote-b")
	if first == second {
		t.Fatal("replacement reused old ID")
	}
	if _, err := y.resolve(ctx, first); !errors.Is(err, errNotFound) {
		t.Fatalf("displaced identity still resolves: %v", err)
	}
	if observe(next, "remote-a") != first {
		t.Fatal("move lost original identity")
	}
	value, err := y.resolve(ctx, first)
	must(t, err)
	if value != next {
		t.Fatal("incorrect relocated path")
	}
	other := &yandexProvider{store: store, token: oauthToken{Account: "other"}}
	ids, err := other.observeResources(ctx, []remoteResource{{Path: next, ResourceID: "remote-a", Type: "file"}}, []string{next})
	must(t, err)
	if ids[next] == first {
		t.Fatal("accounts share identity")
	}
}

func TestFolderScanDiscoversEmptyFoldersAndExternalMoves(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()
	y := &yandexProvider{store: store, token: oauthToken{Account: "account"}}
	ids, err := y.observeResources(ctx, []remoteResource{{Path: "disk:/old", ResourceID: "folder-a", Type: "dir"}}, []string{"disk:/old"})
	must(t, err)
	oldID := ids["disk:/old"]
	y.http = &http.Client{Transport: oauthTestTransport(func(req *http.Request) (*http.Response, error) {
		var body string
		switch req.URL.Query().Get("path") {
		case "disk:/":
			body = `{"path":"disk:/","type":"dir","_embedded":{"total":1,"items":[{"path":"disk:/new","name":"new","type":"dir","resource_id":"folder-a"}]}}`
		case "disk:/new":
			body = `{"path":"disk:/new","type":"dir","resource_id":"folder-a","_embedded":{"total":1,"items":[{"path":"disk:/new/empty","type":"dir","name":"empty","resource_id":"folder-b"}]}}`
		case "disk:/new/empty":
			body = `{"path":"disk:/new/empty","type":"dir","resource_id":"folder-b","_embedded":{"total":0,"items":[]}}`
		default:
			t.Fatalf("unexpected request: %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	scan := newFolderScan()
	for i := 0; i < 3; i++ {
		done, err := scan.step(ctx, y)
		must(t, err)
		if done != (i == 2) {
			t.Fatalf("unexpected completion at step %d", i)
		}
	}
	value, err := y.resolve(ctx, oldID)
	must(t, err)
	if value != "disk:/new" {
		t.Fatalf("folder identity lost: %q", value)
	}
	var emptyID string
	must(t, store.QueryRowContext(ctx, "SELECT id FROM cloud_paths WHERE account=? AND remote_id=?", "account", "folder-b").Scan(&emptyID))
	if emptyID == "" {
		t.Fatal("empty folder was not discovered")
	}
}

func TestCloudListRejectsReplacedFolder(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()
	y := &yandexProvider{store: store, token: oauthToken{Account: "account"}}
	ids, err := y.observeResources(ctx, []remoteResource{{Path: "disk:/folder", ResourceID: "original", Type: "dir"}}, []string{"disk:/folder"})
	must(t, err)
	y.http = &http.Client{Transport: oauthTestTransport(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(
			`{"path":"disk:/folder","type":"dir","resource_id":"replacement","_embedded":{"total":0,"items":[]}}`))}, nil
	})}
	if _, err := y.list(ctx, browseRequest{Resource: ids["disk:/folder"]}); !errors.Is(err, errNotFound) {
		t.Fatalf("stale folder ID opened replacement: %v", err)
	}
}
