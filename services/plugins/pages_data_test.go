package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/pavlith/milo/core/lifecycle"
	pages "github.com/pavlith/milo/plugins/pages/backend"
	milo "github.com/pavlith/milo/sdk/go"
	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/data"
)

func TestPagesDataMigrationAndRestart(t *testing.T) {
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	cid, rid, fid := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32)
	p, err := pages.Open(ctx, dir)
	check(err)
	check(p.SaveCollection(ctx, pages.CollectionSaveRequest{Ref: pages.Ref{ID: cid}, Title: "Shared"}))
	check(p.SaveProperty(ctx, pages.PropertySaveRequest{Ref: pages.Ref{ID: cid, Revision: 1}, PropertyID: fid, Name: "Link", Kind: "reference", Create: true}))
	ref := json.RawMessage(`"milo://pavlith.task/task/abc"`)
	req := pages.RecordSaveRequest{Ref: pages.Ref{ID: cid, Revision: 2}, RecordID: rid, Title: "Row", Changes: []pages.CellChange{{PropertyID: fid, Value: ref}}}
	check(p.SaveRecord(ctx, req))
	check(p.Close())
	store := data.New(t.TempDir())
	manager := lifecycle.NewManager(slog.New(slog.DiscardHandler))
	check(manager.Register(store.Definition()))
	check(manager.Start(ctx))
	defer manager.Shutdown(context.Background())
	host := &Host{services: Services{Data: store}}
	a := &session{Activation: Activation{Manifest: protocol.Manifest{ID: pages.ID, Permissions: []string{dataapi.ReadMethod, dataapi.WriteMethod, dataapi.SchemaPermission}}}, ctx: ctx}
	a.active.Store(true)
	client := milo.NewClient(func(ctx context.Context, method string, params, result any) error {
		wire, err := json.Marshal(params)
		if err != nil {
			return err
		}
		raw, failure := host.call(ctx, a, false, method, wire)
		if failure != nil {
			return failure
		}
		return json.Unmarshal(raw.(json.RawMessage), result)
	})
	activate := func() milo.Handler {
		h := pages.Handler()
		check(h.Activate(ctx, client, protocol.Init{ID: pages.ID, DataDir: dir}))
		return h
	}
	wait := func(value string) {
		t.Helper()
		for deadline := time.Now().Add(3 * time.Second); ; {
			row, err := store.GetRecord(ctx, pages.ID, cid, rid)
			if err == nil && string(row.Values[fid]) == value {
				return
			}
			if time.Now().After(deadline) {
				t.Fatal("not migrated", row, err)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	h := activate()
	defer func() { check(h.Deactivate(ctx)) }()
	wait(string(ref))
	if _, err := store.GetRecord(ctx, data.UserOwner, cid, rid); !errors.Is(err, data.ErrNotFound) {
		t.Fatal("private leak", err)
	}
	check(h.Deactivate(ctx))
	h = activate()
	read, _ := json.Marshal(pages.CellReadRequest{Ref: pages.Ref{ID: cid, Revision: 3}, RecordID: rid})
	result, err := h.Data[pages.ID+".record-cells"](ctx, read)
	check(err)
	if page := result.(pages.CellPage); len(page.Items) != 1 || string(page.Items[0].Value) != string(ref) {
		t.Fatal(page)
	}
	req.Revision = 3
	req.RecordRevision = 1
	req.Changes[0].Value = json.RawMessage("null")
	raw, _ := json.Marshal(req)
	check(h.Actions[pages.ID+".record-save"](ctx, map[string]string{"p0": string(raw)}))
	wait("null")
}
