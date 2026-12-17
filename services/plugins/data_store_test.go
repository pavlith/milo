package plugins

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/data"
)

func TestDataStoreSessionPermissions(t *testing.T) {
	store := data.New(t.TempDir())
	manager := lifecycle.NewManager(slog.New(slog.DiscardHandler))
	if err := manager.Register(store.Definition()); err != nil {
		t.Fatal(err)
	}
	if err := manager.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := manager.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	h := &Host{services: Services{Data: store}}
	sessionFor := func(owner string, grants ...string) *session {
		a := &session{Activation: Activation{Manifest: protocol.Manifest{ID: owner, Permissions: grants}}, ctx: t.Context()}
		a.active.Store(true)
		a.ready.Store(true)
		return a
	}
	owner := sessionFor("fixture.plugin", dataapi.ReadMethod, dataapi.WriteMethod)
	foreign := sessionFor("other.plugin", dataapi.ReadMethod)
	cid := strings.Repeat("a", 32)
	call := func(a *session, method, op string, input any) (any, *protocol.Error) {
		raw, _ := json.Marshal(input)
		wire, _ := json.Marshal(dataapi.Request{Operation: op, Input: raw})
		return h.call(t.Context(), a, true, method, wire)
	}
	if _, failure := call(owner, dataapi.WriteMethod, "collection.create", dataapi.CreateRequest{ID: cid, Name: "Private"}); failure != nil {
		t.Fatal(failure)
	}
	if _, failure := call(foreign, dataapi.ReadMethod, "schema.get", dataapi.CollectionRequest{CollectionID: cid}); failure == nil || failure.Code != protocol.Unavailable {
		t.Fatalf("cross owner: %v", failure)
	}
	if _, failure := call(foreign, dataapi.WriteMethod, "collection.create", dataapi.CreateRequest{ID: strings.Repeat("b", 32), Name: "Denied"}); failure == nil || failure.Code != protocol.PermissionDenied {
		t.Fatalf("missing grant: %v", failure)
	}
	if _, failure := call(owner, dataapi.ReadMethod, "collection.create", dataapi.CreateRequest{ID: strings.Repeat("b", 32), Name: "Denied"}); failure == nil || failure.Code != protocol.PermissionDenied {
		t.Fatalf("wrong method: %v", failure)
	}
	if _, failure := call(owner, dataapi.ReadMethod, "schema.get", map[string]string{"collectionId": cid, "owner": "other.plugin"}); failure == nil || failure.Code != protocol.InvalidArguments {
		t.Fatalf("owner spoof: %v", failure)
	}
	value, failure := call(owner, dataapi.ReadMethod, "schema.get", dataapi.CollectionRequest{CollectionID: cid})
	if failure != nil {
		t.Fatal(failure)
	}
	var schema dataapi.CollectionSchema
	if err := json.Unmarshal(value.(json.RawMessage), &schema); err != nil || schema.Collection.Owner != "fixture.plugin" {
		t.Fatalf("schema: %+v %v", schema, err)
	}
}
