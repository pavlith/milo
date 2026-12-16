package backend

import (
	"encoding/json"
	"strconv"
	"testing"
)

func TestMessageReferences(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	if err != nil { t.Fatal(err) }
	defer s.Close()
	if err := s.SeedDemo(ctx); err != nil { t.Fatal(err) }
	current := func() (*Store, error) { return s, nil }
	search := messageReferences(current, false)
	open := messageReferences(current, true)
	result, err := search(ctx, json.RawMessage(`{"search":"WELCOME"}`))
	if err != nil { t.Fatal(err) }
	var items []struct { ID string `json:"id"`; Name string `json:"name"` }
	if err := json.Unmarshal(result.Value, &items); err != nil || len(items) != 1 || items[0].Name != "Welcome to Milo" {
		t.Fatalf("search: %s, %v", result.Value, err)
	}
	input, err := json.Marshal(map[string]string{"id": items[0].ID})
	if err != nil { t.Fatal(err) }
	id, err := strconv.ParseInt(items[0].ID, 10, 64)
	if err != nil { t.Fatal(err) }
	if _, err := s.db.ExecContext(ctx, "UPDATE messages SET folder_id='milo-demo-sent',uid=2 WHERE id=?", id); err != nil { t.Fatal(err) }
	result, err = open(ctx, input)
	want, _ := json.Marshal([]any{"milo-demo-sent", id})
	if err != nil || result.Action == nil || result.Action.ID != ID+".open-message" || result.Action.Args["resource"] != string(want) {
		t.Fatalf("open: %+v, %v", result.Action, err)
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM messages WHERE id=?", id); err != nil { t.Fatal(err) }
	if _, err := open(ctx, input); err == nil { t.Fatal("deleted message resolved") }
}
