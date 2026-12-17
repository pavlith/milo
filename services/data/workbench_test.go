package data

import (
	"encoding/json"
	"errors"
	dataapi "github.com/pavlith/milo/sdk/go/data"
	"strings"
	"testing"
)

func TestWorkbenchDoesNotAcceptOwnerOrWriteThroughRead(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	w := NewWorkbench(s)
	ctx := t.Context()
	id := strings.Repeat("a", 32)
	request := func(input string) string { return `{"operation":"collection.create","input":` + input + `}` }
	raw := request(`{"id":"` + id + `","name":"User"}`)
	if _, err := w.Read(ctx, raw); !errors.Is(err, ErrPermission) {
		t.Fatalf("read writes: %v", err)
	}
	if _, err := w.Write(ctx, request(`{"id":"`+id+`","name":"User","owner":"other.plugin"}`)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("owner override: %v", err)
	}
	result, err := w.Write(ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	var c Collection
	if err := json.Unmarshal([]byte(result), &c); err != nil || c.Owner != UserOwner {
		t.Fatalf("owner: %+v %v", c, err)
	}
	if _, err := s.Execute(ctx, "other.plugin", dataapi.ReadMethod, dataapi.Request{Operation: "collection.get", Input: json.RawMessage(`{"collectionId":"` + id + `"}`)}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign read: %v", err)
	}
}
