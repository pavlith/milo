package backend

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCloudMoveKeepsCachedIDs(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()

	y := &yandexProvider{store: store, token: oauthToken{Account: "first", Access: "test"}}
	other := &yandexProvider{store: store, token: oauthToken{Account: "second"}}
	paths := []string{"disk:/old", "disk:/old/child.txt", "disk:/old-sibling", "disk:/new"}
	original, err := y.pathIDs(ctx, paths)
	must(t, err)
	otherIDs, err := other.pathIDs(ctx, paths)
	must(t, err)
	y.http = &http.Client{Transport: oauthTestTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost || req.URL.Path != "/v1/disk/resources/move" ||
			req.URL.Query().Get("from") != "disk:/old" || req.URL.Query().Get("path") != "disk:/new" ||
			req.URL.Query().Get("overwrite") != "false" {
			t.Fatalf("unexpected move request: %s %s", req.Method, req.URL)
		}
		return &http.Response{StatusCode: http.StatusCreated, Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})}
	_, err = y.apply(ctx, fileOperation{Operation: "rename", Name: "new"}, Ref{ID: original["disk:/old"]})
	must(t, err)
	after, err := y.pathIDs(ctx, []string{"disk:/new", "disk:/new/child.txt", "disk:/old-sibling", "disk:/old"})
	must(t, err)
	if after["disk:/new"] != original["disk:/old"] ||
		after["disk:/new/child.txt"] != original["disk:/old/child.txt"] ||
		after["disk:/old-sibling"] != original["disk:/old-sibling"] ||
		after["disk:/old"] == original["disk:/old"] {
		t.Fatal("move did not preserve source IDs or reused an old ID")
	}
	if _, err := y.resolve(ctx, original["disk:/new"]); !errors.Is(err, errNotFound) {
		t.Fatalf("stale destination ID: %v", err)
	}
	for value, id := range otherIDs {
		got, err := other.resolve(ctx, id)
		must(t, err)
		if got != value {
			t.Fatal("move changed another account's paths")
		}
	}
	got, err := y.resolve(ctx, original["disk:/old/child.txt"])
	must(t, err)
	if got != "disk:/new/child.txt" {
		t.Fatalf("incorrect relocated path: %q", got)
	}
}
