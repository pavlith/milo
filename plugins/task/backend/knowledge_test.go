package backend

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestKnowledgeTaskProjection(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	id := strings.Repeat("a", 32)
	ref := protocol.ResourceRef{Owner: ID, Type: "task", ID: id}
	input, err := json.Marshal(ref)
	must(t, err)
	must(t, s.Save(ctx, Task{Ref: Ref{ID: id}, Title: "Task title", Notes: "private notes", Status: "todo", Priority: "normal"}))
	reply, err := resolveKnowledge(s, ctx, input)
	must(t, err)
	var result protocol.ResourceLookup
	must(t, protocol.Decode(reply.Value, &result))
	if result.Status != "found" || result.Resource == nil || result.Resource.Ref != ref ||
		result.Resource.Title != "Task title" || result.Resource.Revision != "1" ||
		reply.Action != nil || strings.Contains(string(reply.Value), "private notes") {
		t.Fatalf("unexpected projection: %s", reply.Value)
	}
	must(t, s.Delete(ctx, Ref{ID: id, Revision: 1}))
	reply, err = resolveKnowledge(s, ctx, input)
	must(t, err)
	result = protocol.ResourceLookup{}
	must(t, protocol.Decode(reply.Value, &result))
	if result.Status != "missing" || result.Resource != nil {
		t.Fatalf("deleted task: %s", reply.Value)
	}
	ref.Owner = "example.foreign"
	input, err = json.Marshal(ref)
	must(t, err)
	if _, err := resolveKnowledge(s, ctx, input); err == nil {
		t.Fatal("foreign resource accepted")
	}
}
