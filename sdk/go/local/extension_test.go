package local

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestDecodeActionJSON(t *testing.T) {
	var input struct{ Name string }
	if err := DecodeActionJSON(map[string]string{"part1": `на"}`, "part0": `{"Name":"Ан`}, "part", &input); err != nil || input.Name != "Анна" {
		t.Fatalf("decoded input = %+v, error = %v", input, err)
	}
	for _, args := range []map[string]string{
		nil,
		{"p0": `{"Name":"test"}`, "p2": ""},
		{"p0": `{"Name":"` + strings.Repeat("ё", 256) + `"}`},
		{"p0": `{"Unknown":true}`},
		{"p0": `{} {}`},
	} {
		assertCode(t, DecodeActionJSON(args, "p", &input), protocol.InvalidArguments)
	}
}

type testStore struct {
	calls, closes int
}

func (s *testStore) Close() error {
	s.closes++
	return nil
}

func TestHandlerOwnsStoreLifecycle(t *testing.T) {
	const owner = "example.owner"
	store := &testStore{}
	handler := Handler(owner, func(_ context.Context, dir string) (*testStore, error) {
		if dir != "/assigned" {
			t.Fatalf("open got directory %q", dir)
		}
		return store, nil
	}, Operations[*testStore]{
		Actions: map[string]func(*testStore, context.Context, map[string]string) error{
			"save": ActionJSON(func(s *testStore, _ context.Context, input struct{ Count int }) error {
				s.calls += input.Count
				return nil
			}),
		},
	})
	ctx := t.Context()
	invoke := handler.Actions[owner+".save"]
	args := map[string]string{"p0": `{"Count":2}`}
	assertCode(t, invoke(ctx, args), protocol.Unavailable)
	assertCode(t, handler.Activate(ctx, nil, protocol.Init{ID: "another.owner"}), protocol.PermissionDenied)
	if err := handler.Activate(ctx, nil, protocol.Init{ID: owner, DataDir: "/assigned"}); err != nil {
		t.Fatal(err)
	}
	if err := invoke(ctx, args); err != nil || store.calls != 2 {
		t.Fatalf("action calls = %d, error = %v", store.calls, err)
	}
	for range 2 {
		if err := handler.Deactivate(ctx); err != nil {
			t.Fatal(err)
		}
	}
	assertCode(t, invoke(ctx, args), protocol.Unavailable)
	assertCode(t, handler.Activate(ctx, nil, protocol.Init{ID: owner}), protocol.Unavailable)
	if store.closes != 1 {
		t.Fatalf("store closed %d times", store.closes)
	}
}

func assertCode(t *testing.T, err error, code int) {
	t.Helper()
	var protocolErr *protocol.Error
	if !errors.As(err, &protocolErr) || protocolErr.Code != code {
		t.Fatalf("expected code %d, got %v", code, err)
	}
}
