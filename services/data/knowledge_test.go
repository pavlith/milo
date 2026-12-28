package data

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestKnowledgePagesDistinctRevisionBoundEdges(t *testing.T) {
	ctx := t.Context()
	s, _ := startService(t, t.TempDir())
	cid, rid, f, g := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32), strings.Repeat("d", 32)
	if _, err := s.CreateCollection(ctx, UserOwner, cid, "Edges"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReplaceSchema(ctx, UserOwner, cid, 1, "", []Field{{ID: f, Name: "First", Kind: FieldMultiReference}, {ID: g, Name: "Second", Kind: FieldMultiReference}}); err != nil {
		t.Fatal(err)
	}
	var targets []string
	for i := range 90 {
		targets = append(targets, "milo://example.notes/item/"+strconv.Itoa(i))
	}
	raw, _ := json.Marshal(targets)
	if _, err := s.CreateRecord(ctx, UserOwner, cid, 2, rid, RecordValues{f: raw, g: raw}); err != nil {
		t.Fatal(err)
	}
	ref, _ := RecordReference(cid, rid)
	req := protocol.ResourceRelationRequest{Source: ref, Revision: "2:1"}
	first, err := s.KnowledgeEdges(ctx, req)
	if err != nil || !first.ValidFor(req) || first.Next != 64 {
		t.Fatal(first.Next, err)
	}
	req.Offset = first.Next
	last, err := s.KnowledgeEdges(ctx, req)
	if err != nil || !last.ValidFor(req) || last.Next != 0 || len(last.Edges) != 27 {
		t.Fatal(len(last.Edges), err)
	}
	seen := map[protocol.ResourceEdge]bool{}
	for _, edge := range append(first.Edges, last.Edges...) {
		if seen[edge] {
			t.Fatal(edge)
		}
		seen[edge] = true
	}
	if _, err := s.UpdateRecord(ctx, UserOwner, cid, 2, rid, 1, RecordValues{g: json.RawMessage("null")}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.KnowledgeEdges(ctx, req); !errors.Is(err, ErrRevision) {
		t.Fatal(err)
	}
}
