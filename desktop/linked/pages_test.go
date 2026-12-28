package linked

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pavlith/milo/core"
	"github.com/pavlith/milo/core/lifecycle"
	pages "github.com/pavlith/milo/plugins/pages/backend"
	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/action"
	"github.com/pavlith/milo/services/data"
	"github.com/pavlith/milo/services/graph"
	"github.com/pavlith/milo/services/plugins"
	"github.com/pavlith/milo/services/system"
)

func TestPagesDataMigrationAndRestart(t *testing.T) {
	for _, name := range []string{"acknowledged", "pending", "conflict"} {
		t.Run(name, func(t *testing.T) { testPagesMigration(t, name) })
	}
}

func testPagesMigration(t *testing.T, mode string) {
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	root := t.TempDir()
	cid, rid, fid, title := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32), strings.Repeat("d", 32)
	schema := pages.Schema()
	path := filepath.Join(root, schema.LegacyFile)
	db, err := local.OpenSQLite(ctx, filepath.Dir(path), filepath.Base(path), schema.Baseline, schema.Initial...)
	check(err)
	_, err = db.ExecContext(ctx, `CREATE TABLE data_bindings(collection_id TEXT PRIMARY KEY REFERENCES collections(id),title_id TEXT NOT NULL UNIQUE,schema_revision INTEGER NOT NULL);
 CREATE TABLE data_pending(seq INTEGER PRIMARY KEY AUTOINCREMENT,collection_id TEXT NOT NULL REFERENCES collections(id),record_id TEXT NOT NULL,UNIQUE(collection_id,record_id));`)
	check(err)
	_, err = db.ExecContext(ctx, "INSERT INTO collections VALUES(?,?,?,2,1,1,0)", cid, "Shared", "shared")
	check(err)
	_, err = db.ExecContext(ctx, "INSERT INTO collection_properties VALUES(?,?,?,?,'text',0,0)", fid, cid, "Note", "note")
	check(err)
	_, err = db.ExecContext(ctx, "INSERT INTO collection_records VALUES(?,?,?,?,NULL,1,1,1,0)", rid, cid, "Row", "row")
	check(err)
	_, err = db.ExecContext(ctx, "INSERT INTO collection_cells VALUES(?,?,?,?)", cid, rid, fid, `"actual"`)
	check(err)
	_, err = db.ExecContext(ctx, "INSERT INTO data_bindings VALUES(?,?,2)", cid, title)
	check(err)
	if mode == "pending" {
		_, err = db.ExecContext(ctx, "INSERT INTO data_pending(collection_id,record_id) VALUES(?,?)", cid, rid)
		check(err)
	}
	check(db.Close())
	start := func(store *data.Service) *lifecycle.Manager {
		manager := lifecycle.NewManager(slog.New(slog.DiscardHandler))
		check(manager.Register(store.Definition()))
		check(manager.Start(ctx))
		return manager
	}
	old := data.New(root)
	manager := start(old)
	_, err = old.CreateCollection(ctx, pages.ID, cid, "Shared · "+cid[:12])
	check(err)
	fields := []data.Field{{ID: title, Name: "Title", Kind: data.FieldText}, {ID: fid, Name: "Note", Kind: data.FieldText}}
	_, err = old.ReplaceSchema(ctx, pages.ID, cid, 1, "", fields)
	check(err)
	value := json.RawMessage(`"older"`)
	if mode == "acknowledged" {
		value = json.RawMessage(`"actual"`)
	}
	_, err = old.CreateRecord(ctx, pages.ID, cid, 2, rid, data.RecordValues{title: json.RawMessage(`"Row"`), fid: value})
	check(err)
	check(manager.Shutdown(context.Background()))
	if mode == "conflict" {
		store := data.New(root)
		_, err := registerPages(store)
		check(err)
		manager := lifecycle.NewManager(slog.New(slog.DiscardHandler))
		check(manager.Register(store.Definition()))
		if err := manager.Start(ctx); err == nil {
			t.Fatal("unacknowledged divergence accepted")
		}
		old := data.New(root)
		manager = start(old)
		defer manager.Shutdown(context.Background())
		row, err := old.GetRecord(ctx, pages.ID, cid, rid)
		check(err)
		if string(row.Values[fid]) != string(value) {
			t.Fatal("mirror was lost")
		}
		return
	}
	backup := filepath.Join(root, "snapshot.zip")
	restored := filepath.Join(root, "restored")
	for i, dir := range []string{root, root, restored} {
		store := data.New(dir)
		repo, err := registerPages(store)
		check(err)
		manager := start(store)
		if _, err := store.GetCollection(ctx, pages.ID, cid); !errors.Is(err, data.ErrNotFound) {
			t.Fatalf("mirror remains: %v", err)
		}
		p, err := pages.Open(ctx, repo)
		check(err)
		page, err := p.ReadCells(ctx, pages.CellReadRequest{Ref: pages.Ref{ID: cid, Revision: 2}, RecordID: rid})
		check(err)
		if len(page.Items) != 1 || string(page.Items[0].Value) != `"actual"` {
			t.Fatal(page)
		}
		check(p.Close())
		var pending int
		check(repo.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE name IN ('data_pending','data_bindings')").Scan(&pending))
		if pending != 0 {
			t.Fatal("old bridge remains")
		}
		if i == 0 {
			_, err := store.Backup(ctx, backup)
			check(err)
			_, err = data.RestoreSnapshot(ctx, backup, restored)
			check(err)
		}
		check(manager.Shutdown(context.Background()))
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	backups, err := os.ReadDir(filepath.Join(root, "backups"))
	check(err)
	if len(backups) != 2 {
		t.Fatal(backups)
	}
}

func TestPagesManifestAndActivation(t *testing.T) {
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	root := t.TempDir()
	modules, err := system.New(core.Paths{Data: root}, slog.New(slog.DiscardHandler), func(string, any) {})
	check(err)
	services := modules.PluginServices()
	services.Linked, err = Register(modules.Data)
	check(err)
	services.Knowledge, err = graph.New(modules.Data)
	check(err)
	check(modules.Manager.Register(services.Knowledge.Definition()))
	host := plugins.New(root, services, nil)
	check(modules.Manager.Register(host.Definition()))
	check(modules.Manager.Start(ctx))
	defer modules.Manager.Shutdown(context.Background())
	pkg := t.TempDir()
	for _, file := range []string{"manifest.json", "locale/en.json", "locale/ru.json"} {
		contents, err := os.ReadFile(filepath.Join("../../plugins/pages", file))
		check(err)
		target := filepath.Join(pkg, file)
		check(os.MkdirAll(filepath.Dir(target), 0700))
		check(os.WriteFile(target, contents, 0600))
	}
	check(os.MkdirAll(filepath.Join(pkg, "frontend"), 0700))
	check(os.WriteFile(filepath.Join(pkg, "frontend/index.html"), []byte("<p>fixture</p>"), 0600))
	w := plugins.NewWorkbench(host)
	check(w.Install(pkg))
	a, err := w.Prepare(ctx, pages.ID)
	check(err)
	check(w.Commit(ctx, pages.ID, a.Session))
	id := strings.Repeat("a", 32)
	request, err := json.Marshal(pages.CollectionSaveRequest{Ref: pages.Ref{ID: id}, Title: "Notes"})
	check(err)
	check(modules.Actions.Invoke(ctx, action.Reference{ID: pages.ID + ".collection-save", Args: map[string]string{"p0": string(request)}}, pages.ID, nil))
	pageRef := protocol.ResourceRef{Owner: pages.ID, Type: "collection", ID: id}
	query := dataapi.ProviderQuery{IDs: []string{pages.ID + "/collection"}, Query: "Notes", Limit: 5}
	found, err := modules.Data.SearchProviders(ctx, data.UserOwner, query)
	check(err)
	if len(found.Items) != 1 || found.Items[0].Ref != pageRef {
		t.Fatal(found)
	}
	if _, err := modules.Data.SearchProviders(ctx, pages.ID, query); !errors.Is(err, data.ErrPermission) {
		t.Fatalf("cross-owner search: %v", err)
	}

	cid, rid, fid := strings.Repeat("b", 32), strings.Repeat("c", 32), strings.Repeat("d", 32)
	_, err = modules.Data.CreateCollection(ctx, data.UserOwner, cid, "Resources")
	check(err)
	_, err = modules.Data.ReplaceSchema(ctx, data.UserOwner, cid, 1, "", []data.Field{
		{ID: fid, Name: "Pages collection", Kind: data.FieldReference},
	})
	check(err)
	uri, err := json.Marshal(pageRef.URI())
	check(err)
	_, err = modules.Data.CreateRecord(ctx, data.UserOwner, cid, 2, rid, data.RecordValues{fid: uri})
	check(err)
	recordRef, err := data.RecordReference(cid, rid)
	check(err)
	q := protocol.ResourceNeighborQuery{Ref: recordRef, Direction: "outgoing", Kind: "references"}
	neighbors, err := services.Knowledge.ResourceNeighbors(ctx, q, func(protocol.ResourceRef) bool { return true })
	check(err)
	if !neighbors.ValidFor(q) || len(neighbors.Items) != 1 || neighbors.Items[0].Relation.Target != pageRef {
		t.Fatal(neighbors)
	}
	check(services.Knowledge.RefreshRelations(ctx, recordRef, func(protocol.ResourceRef) bool { return true }))
	backlinks := protocol.ResourceNeighborQuery{Ref: pageRef, Direction: "incoming", Kind: "references"}
	incoming, err := services.Knowledge.ResourceNeighbors(ctx, backlinks, func(protocol.ResourceRef) bool { return true })
	check(err)
	if !incoming.ValidFor(backlinks) || len(incoming.Items) != 1 || incoming.Items[0].Relation.Source != recordRef {
		t.Fatal(incoming)
	}
	// Write the reverse reference through the Pages domain action.
	propertyID, pageRecordID := strings.Repeat("e", 32), strings.Repeat("f", 32)
	runPages := func(actionID string, input any) {
		t.Helper()
		params, err := json.Marshal(input)
		check(err)
		check(modules.Actions.Invoke(ctx, action.Reference{ID: pages.ID + "." + actionID, Args: map[string]string{"p0": string(params)}}, pages.ID, nil))
	}
	runPages("property-save", pages.PropertySaveRequest{
		Ref: pages.Ref{ID: id, Revision: 1}, PropertyID: propertyID, Name: "Data record", Kind: "reference", Create: true,
	})
	recordURI, err := json.Marshal(recordRef.URI())
	check(err)
	runPages("record-save", pages.RecordSaveRequest{
		Ref: pages.Ref{ID: id, Revision: 2}, RecordID: pageRecordID, Title: "Linked",
		Changes: []pages.CellChange{{PropertyID: propertyID, Value: recordURI}},
	})
	pageRecord := protocol.ResourceRef{Owner: pages.ID, Type: "record", ID: pageRecordID}
	qPages := protocol.ResourceNeighborQuery{Ref: pageRecord, Direction: "outgoing", Kind: "references"}
	related, err := services.Knowledge.ResourceNeighbors(ctx, qPages, func(protocol.ResourceRef) bool { return true })
	check(err)
	if !related.ValidFor(qPages) || len(related.Items) != 1 || related.Items[0].Relation.Target != recordRef {
		t.Fatal(related)
	}
	denied, err := services.Knowledge.ResourceNeighbors(ctx, q, func(ref protocol.ResourceRef) bool { return ref == recordRef })
	check(err)
	if len(denied.Items) != 0 {
		t.Fatal(denied)
	}
	w.Deactivate(pages.ID, a.Session)
	unavailable, err := modules.Data.SearchProviders(ctx, data.UserOwner, query)
	check(err)
	if len(unavailable.Items) != 0 || len(unavailable.Unavailable) != 1 || unavailable.Unavailable[0] != query.IDs[0] {
		t.Fatal(unavailable)
	}
	links, err := modules.Data.ListRecordRelations(ctx, data.UserOwner, cid, rid, 0, 10)
	check(err)
	if len(links.Items) != 1 || links.Items[0].Target != pageRef {
		t.Fatal(links)
	}
	a, err = w.Prepare(ctx, pages.ID)
	check(err)
	check(w.Commit(ctx, pages.ID, a.Session))
	reply := w.Call(ctx, pages.ID, a.Session, "data.query", `{"id":"pavlith.document.collection-get","input":{"id":"`+id+`"}}`)
	if reply.Error != nil || !strings.Contains(reply.JSON, "Notes") {
		t.Fatal(reply)
	}
}
