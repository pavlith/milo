package backend

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestKnowledgeOutgoingSnapshot(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	a, b := strings.Repeat("a", 32), strings.Repeat("b", 32)
	for _, id := range []string{a, b} {
		must(t, s.Save(ctx, Task{Ref: Ref{ID: id}, Title: id, Status: "todo", Priority: "normal"}))
	}
	must(t, s.AddRelation(ctx, RelationChange{TaskID: a, Relation: Relation{ID: strings.Repeat("c", 32), Kind: "blocks", Target: b}}))
	must(t, s.AddRelation(ctx, RelationChange{TaskID: a, Relation: Relation{ID: strings.Repeat("d", 32), Kind: "mail", Target: "42", Title: "Not exported"}}))
	ref := protocol.ResourceRef{Owner: ID, Type: "task", ID: a}
	input, err := json.Marshal(ref)
	must(t, err)
	reply, err := knowledgeRelations(s, ctx, input)
	must(t, err)
	var result protocol.ResourceRelations
	must(t, protocol.Decode(reply.Value, &result))
	if result.Source != ref || len(result.Edges) != 2 || result.Edges[0].Target.ID != b ||
		result.Edges[1].Target.Type != "message" || result.Edges[1].Target.ID != "42" ||
		strings.Contains(string(reply.Value), "Not exported") {
		t.Fatalf("snapshot: %s", reply.Value)
	}
	must(t, s.RemoveRelation(ctx, RelationRemove{TaskID: a, ID: strings.Repeat("d", 32)}))
	reply, err = knowledgeRelations(s, ctx, input)
	must(t, err)
	must(t, protocol.Decode(reply.Value, &result))
	if len(result.Edges) != 1 {
		t.Fatalf("removed edge: %s", reply.Value)
	}
}
