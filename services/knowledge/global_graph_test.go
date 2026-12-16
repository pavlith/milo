package knowledge

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestGlobalGraphLiveIndexPages(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	ref := func(id string) protocol.ResourceRef {
		return protocol.ResourceRef{Owner: "example.notes", Type: "block", ID: id}
	}
	a, b, stale, denied := ref("a"), ref("b"), ref("stale"), ref("denied")
	var callsDenied int
	links := []protocol.ResourceEdge{{Target: b, Kind: "references"}}
	owner, err := s.AttachProvider(&lifecycle.Scope{}, a.Owner,
		func(_ context.Context, r protocol.ResourceRef) (Resource, error) {
			if r == denied {
				callsDenied++
			}
			if r == stale {
				return Resource{}, ErrNotFound
			}
			return Resource{Ref: r, Title: "Live " + r.ID, Revision: "2"}, nil
		}, func(_ context.Context, r protocol.ResourceRef) (protocol.ResourceRelations, error) {
			edges := []protocol.ResourceEdge{}
			if r == a {
				edges = links
			}
			return protocol.ResourceRelations{Source: r, Edges: edges}, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	all := []protocol.ResourceRef{a, b, stale, denied}
	for i := 0; i < 12; i++ {
		all = append(all, ref(fmt.Sprintf("n%d", i)))
	}
	for _, r := range all {
		if err := owner.Publish(ctx, Resource{Ref: r, Title: "Cached", Revision: "1"}); err != nil {
			t.Fatal(err)
		}
	}
	for _, edge := range []Relation{
		{Source: a, Target: b, Kind: "references"},
		{Source: b, Target: a, Kind: "references"},
		{Source: a, Target: stale, Kind: "references"},
		{Source: a, Target: denied, Kind: "references"},
	} {
		if err := owner.Link(ctx, edge); err != nil {
			t.Fatal(err)
		}
	}
	allow := func(r protocol.ResourceRef) bool { return r != denied }
	after := ""
	seen := map[protocol.ResourceRef]bool{}
	totalEdges := 0
	for pages := 0; ; pages++ {
		if pages > 10 {
			t.Fatal("cursor did not terminate")
		}
		page, err := s.GlobalGraph(ctx, after, allow)
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Nodes) > 24 || len(page.Edges) > 8 {
			t.Fatalf("page bounds: %+v", page)
		}
		pageIDs := map[protocol.ResourceRef]bool{}
		for _, node := range page.Nodes {
			if node.Ref == stale || node.Ref == denied || node.Title != "Live "+node.Ref.ID {
				t.Fatalf("unverified node: %+v", node)
			}
			seen[node.Ref], pageIDs[node.Ref] = true, true
		}
		for _, edge := range page.Edges {
			if edge.Source != a || edge.Target != b || !pageIDs[edge.Source] || !pageIDs[edge.Target] {
				t.Fatalf("unverified edge: %+v", edge)
			}
			totalEdges++
		}
		if page.Next == "" {
			break
		}
		after = page.Next
	}
	if totalEdges != 1 || len(seen) != len(all)-2 || callsDenied != 0 {
		t.Fatalf("coverage: %d resources, %d edges, %d denied calls", len(seen), totalEdges, callsDenied)
	}
	links = nil
	page, err := s.GlobalGraph(ctx, "", allow)
	if err != nil || len(page.Edges) != 0 {
		t.Fatalf("stale edge retained: %+v %v", page, err)
	}
	for _, bad := range []string{"-1:-1", "1:01", "-2:0", "bogus", "9223372036854775808:0"} {
		if _, err := s.GlobalGraph(ctx, bad, allow); !errors.Is(err, ErrInvalid) {
			t.Fatalf("bad cursor accepted: %q %v", bad, err)
		}
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.GlobalGraph(canceled, "", allow); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}
