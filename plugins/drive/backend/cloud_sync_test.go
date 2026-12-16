package backend

import (
	"errors"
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
