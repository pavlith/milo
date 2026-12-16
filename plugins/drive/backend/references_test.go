package backend

import (
	"encoding/json"
	"testing"
)

func TestLocalReferences(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	must(t, s.Folder(ctx, Location{Ref: Ref{ID: folderID}, Name: "Projects"}))
	must(t, s.Folder(ctx, Location{Ref: Ref{ID: childID}, Parent: folderID, Name: "Milo"}))
	result, err := searchReferences(s, ctx, json.RawMessage(`{"search":"MILO"}`))
	must(t, err)
	var items []struct { ID string `json:"id"`; Name string `json:"name"` }
	must(t, json.Unmarshal(result.Value, &items))
	if len(items) != 1 || items[0].ID != childID || items[0].Name != "Milo" {
		t.Fatalf("search: %+v", items)
	}
	input, err := json.Marshal(EntryID{ID: childID})
	must(t, err)
	must(t, s.Move(ctx, Location{Ref: Ref{ID: childID, Revision: 1}, Parent: folderID, Name: "Renamed"}))
	result, err = openReference(s, ctx, input)
	must(t, err)
	if result.Action == nil || result.Action.ID != ID+".open" || result.Action.Args["resource"] != childID {
		t.Fatal(result)
	}
	must(t, s.Trash(ctx, TrashRequest{Ref: Ref{ID: folderID, Revision: 1}}))
	if _, err := openReference(s, ctx, input); err == nil {
		t.Fatal("trashed descendant resolved")
	}
}
