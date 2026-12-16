package backend

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestTaskResourcePreview(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	id := strings.Repeat("a", 32)
	must(t, s.Save(ctx, Task{Ref: Ref{ID: id}, Title: "Task", Notes: "private notes", Status: "todo", Priority: "normal", Due: "2027-01-01"}))
	input, err := json.Marshal(taskID{ID: id})
	must(t, err)
	result, err := previewTask(s, ctx, input)
	must(t, err)
	var preview protocol.ResourcePreview
	must(t, protocol.Decode(result.Value, &preview))
	if !preview.ValidFor(protocol.ResourceRef{Owner: ID, Type: "task", ID: id}) || len(preview.Fields) != 3 ||
		strings.Contains(string(result.Value), "private notes") || result.Action != nil {
		t.Fatalf("invalid task preview: %s", result.Value)
	}
}
