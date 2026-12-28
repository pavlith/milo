package plugins

import (
	"context"
	"encoding/json"
	milo "github.com/pavlith/milo/sdk/go"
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
	owner := sessionFor("fixture.plugin", dataapi.ReadMethod, dataapi.WriteMethod, dataapi.SchemaPermission)
	foreign := sessionFor("other.plugin", dataapi.ReadMethod)
	writer := sessionFor("other.plugin", dataapi.ReadMethod, dataapi.WriteMethod)
	cid := strings.Repeat("a", 32)
	call := func(a *session, method, op string, input any) (any, *protocol.Error) {
		raw, _ := json.Marshal(input)
		wire, _ := json.Marshal(dataapi.Request{Operation: op, Input: raw})
		return h.call(t.Context(), a, true, method, wire)
	}
	if _, failure := call(writer, dataapi.WriteMethod, "collection.create", dataapi.CreateRequest{ID: cid, Name: "Denied"}); failure == nil || failure.Code != protocol.PermissionDenied {
		t.Fatal(failure)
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

func TestDeclaredSchemasActivateBeforeBackend(t *testing.T) {
	bundle := testBundle()
	m := &bundle.Manifest
	m.DataSchemas = []dataapi.Declaration{{Namespace: "notes", Version: 1, Name: "Notes", Fields: []dataapi.Field{{ID: strings.Repeat("a", 32), Name: "Title", Kind: dataapi.FieldText}}}}
	m.Permissions = []string{dataapi.ReadMethod, dataapi.WriteMethod}
	if err := validateContributions(*m, true, false); err == nil {
		t.Fatal("missing schema grant accepted")
	}
	m.Permissions = append(m.Permissions, dataapi.SchemaPermission)
	var observed dataapi.Registration
	bundle.Backend = func() milo.Handler {
		return milo.Handler{Activate: func(ctx context.Context, c *milo.Client, _ protocol.Init) error {
			var err error
			observed, err = c.DataStore().ResolveSchema(ctx, "notes")
			return err
		}}
	}
	host, _ := testHost(t, func(dir string, services Services) *Host {
		services.Data = data.New(dir)
		h, err := newBundled(dir, services, nil, "android-arm64", []Bundle{bundle})
		if err != nil {
			t.Fatal(err)
		}
		return h
	})
	w := NewWorkbench(host)
	token := startPlugin(t, w, m.ID)
	if observed.Namespace != "notes" || observed.CollectionID == "" {
		t.Fatal(observed)
	}
	a := host.find(m.ID, token)
	call := func(op string, input any) *protocol.Error {
		raw, _ := json.Marshal(input)
		params, _ := json.Marshal(dataapi.Request{Operation: op, Input: raw})
		_, err := host.call(t.Context(), a, false, dataapi.WriteMethod, params)
		return err
	}
	if err := call("schema.replace", dataapi.ReplaceSchemaRequest{CollectionID: observed.CollectionID, Revision: observed.Revision}); err == nil || err.Code != protocol.PermissionDenied {
		t.Fatal(err)
	}
	w.Deactivate(m.ID, token)
	if err := call("collection.create", dataapi.CreateRequest{ID: strings.Repeat("b", 32), Name: "Expired"}); err == nil || err.Code != protocol.Unavailable {
		t.Fatal(err)
	}
	first := observed
	startPlugin(t, w, m.ID)
	if observed != first {
		t.Fatal("registration changed on restart")
	}
}
