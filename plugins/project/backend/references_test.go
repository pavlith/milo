package backend

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestTaskReferenceCapability(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id := strings.Repeat("a", 32)
	if err := s.Save(ctx, Task{Ref: Ref{ID: id}, Title: "Project task", Notes: "private task note", Status: "todo", Priority: "normal"}); err != nil {
		t.Fatal(err)
	}
	reply, err := searchTaskReferences(s, ctx, json.RawMessage(`{"search":"Project"}`))
	if err != nil {
		t.Fatal(err)
	}
	var items []struct {
		ID string `json:"id"`
		Name string `json:"name"`
	}
	if err := protocol.Decode(reply.Value, &items); err != nil || len(items) != 1 || items[0].ID != id || items[0].Name != "Project task" || reply.Action != nil || strings.Contains(string(reply.Value), "private task note") {
		t.Fatalf("unexpected search response: %s (%v)", reply.Value, err)
	}
	reply, err = openTaskReference(s, ctx, json.RawMessage(`{"id":"`+id+`"}`))
	if err != nil || reply.Action == nil || reply.Action.ID != ID+".open" || reply.Action.Args["resource"] != id {
		t.Fatalf("open: %+v %v", reply, err)
	}
	if _, err := openTaskReference(s, ctx, json.RawMessage(`{"id":"`+strings.Repeat("b", 32)+`"}`)); err == nil {
		t.Fatal("missing task opened")
	}
	if _, err := searchTaskReferences(s, ctx, json.RawMessage(`{"search":""}`)); err == nil {
		t.Fatal("blank search accepted")
	}
}
