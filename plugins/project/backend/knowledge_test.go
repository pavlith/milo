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

func TestKnowledgeTaskContent(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()
	project := Project{ID: strings.Repeat("a", 32), Name: "Private project"}
	must(t, store.CreateProject(ctx, project))
	task := Task{Ref: Ref{ID: strings.Repeat("b", 32)}, Title: "Check build", Notes: "Review Linux",
		ProjectID: project.ID, Status: "todo", Priority: "high", Due: "2026-12-10"}
	must(t, store.Save(ctx, task))
	must(t, store.Save(ctx, Task{Ref: Ref{ID: strings.Repeat("c", 32)}, Parent: task.ID, Title: "Private child", Status: "todo", Priority: "normal"}))
	request := protocol.ResourceContentRequest{Version: protocol.ResourceContentVersion,
		Ref: protocol.ResourceRef{Owner: ID, Type: "task", ID: task.ID}, Revision: "1", MaxBytes: 1024}
	input, err := json.Marshal(request)
	must(t, err)
	reply, err := knowledgeContent(store, ctx, input)
	must(t, err)
	var content protocol.ResourceContent
	must(t, protocol.Decode(reply.Value, &content))
	want := "title: Check build\nstatus: todo\npriority: high\ndue: 2026-12-10\ndescription:\nReview Linux"
	if !content.ValidFor(request) || content.Fragments[0].FragmentID != "task" || content.Fragments[0].Text != want || content.Fragments[0].Partial {
		t.Fatalf("unexpected task content: %+v", content)
	}
	must(t, store.SetStatus(ctx, StatusChange{Ref: Ref{ID: task.ID, Revision: 1}, Status: "done"}))
	if _, err := knowledgeContent(store, ctx, input); err == nil {
		t.Fatal("an old task revision remained readable")
	}
}
