package knowledge

import (
	"context"
	"errors"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func beginTraversal(t *testing.T, q AIContextRequest, scope AIContextScope) *AIContextAccess {
	t.Helper()
	p := newTestAIContextPolicy(t, t.Context(), q, scope)
	a, err := p.Begin(q)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	return a
}

func TestAIContextTraversalScopeAndBounds(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ref := func(id string) protocol.ResourceRef {
		return protocol.ResourceRef{Owner: "example.notes", Type: "block", ID: id}
	}
	a, b, c, d, e := ref("a"), ref("b"), ref("c"), ref("d"), ref("e")
	links := map[protocol.ResourceRef][]protocol.ResourceEdge{
		a: {{Target: b, Kind: "contains"}, {Target: c, Kind: "references"}, {Target: d, Kind: "references"}},
		b: {{Target: e, Kind: "references"}, {Target: a, Kind: "references"}},
		e: {},
	}
	calls := map[protocol.ResourceRef]int{}
	_, err := s.AttachProvider(&lifecycle.Scope{}, a.Owner,
		func(_ context.Context, ref protocol.ResourceRef) (Resource, error) {
			calls[ref]++
			return Resource{Ref: ref, Title: ref.ID, Revision: "1"}, nil
		}, func(_ context.Context, ref protocol.ResourceRef) (protocol.ResourceRelations, error) {
			return protocol.ResourceRelations{Source: ref, Edges: links[ref]}, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	q := AIContextRequest{Version: AIContextVersion, Seed: a, Depth: 2, Direction: Outgoing,
		MaxNodes: 3, MaxEdges: 4, MaxBytes: 4096}
	access := beginTraversal(t, q, AIContextScope{Refs: []protocol.ResourceRef{b, d, e}})
	allow := func(r protocol.ResourceRef) bool { return r != d }
	got, err := s.TraverseAIContext(access, allow)
	if err != nil || !got.ValidFor(q) || !got.Incomplete || got.Truncated ||
		len(got.Nodes) != 3 || len(got.Edges) != 3 ||
		got.Nodes[1].Resource.Ref != b || got.Nodes[2].Resource.Ref != e ||
		got.Nodes[2].Depth != 2 || calls[c] != 0 || calls[d] != 0 {
		t.Fatalf("scope/bounds: %+v, calls=%+v, err=%v", got, calls, err)
	}
	if _, err := access.Encode(got); err != nil {
		t.Fatal(err)
	}
	if _, err := s.TraverseAIContext(access, allow); !errors.Is(err, ErrAIContextAccess) {
		t.Fatal("repeated traversal accepted")
	}
	page, err := s.Relations(t.Context(), a, Outgoing, 0, 10)
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("traversal wrote index: %+v %v", page, err)
	}
	q.MaxNodes = 1
	limited := beginTraversal(t, q, AIContextScope{Refs: []protocol.ResourceRef{b}})
	got, err = s.TraverseAIContext(limited, allow)
	if err != nil || !got.Truncated || len(got.Nodes) != 1 || len(got.Edges) != 0 {
		t.Fatalf("node limit: %+v %v", got, err)
	}
}

func TestAIContextTraversalIncoming(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	a := protocol.ResourceRef{Owner: "example.notes", Type: "block", ID: "a"}
	b := protocol.ResourceRef{Owner: "example.tasks", Type: "task", ID: "b"}
	publishResource(t, s, b)
	calls := 0
	links := []protocol.ResourceEdge{{Target: b, Kind: "references"}}
	_, err := s.AttachProvider(&lifecycle.Scope{}, a.Owner,
		func(_ context.Context, ref protocol.ResourceRef) (Resource, error) {
			calls++
			return Resource{Ref: ref, Title: "Source", Revision: "1"}, nil
		}, func(_ context.Context, ref protocol.ResourceRef) (protocol.ResourceRelations, error) {
			return protocol.ResourceRelations{Source: ref, Edges: links}, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	allow := func(protocol.ResourceRef) bool { return true }
	if err := s.RefreshRelations(ctx, a, allow); err != nil {
		t.Fatal(err)
	}
	q := AIContextRequest{Version: AIContextVersion, Seed: b, Depth: 1, Direction: Incoming,
		MaxNodes: 4, MaxEdges: 4, MaxBytes: 4096}
	calls = 0
	denied := beginTraversal(t, q, AIContextScope{})
	got, err := s.TraverseAIContext(denied, allow)
	if err != nil || len(got.Nodes) != 1 || !got.Incomplete || !got.IncomingIndexed || calls != 0 {
		t.Fatalf("denied backlink resolved: %+v %v calls=%d", got, err, calls)
	}
	approved := beginTraversal(t, q, AIContextScope{Refs: []protocol.ResourceRef{a}})
	got, err = s.TraverseAIContext(approved, allow)
	if err != nil || !got.ValidFor(q) || len(got.Nodes) != 2 || len(got.Edges) != 1 ||
		got.Edges[0] != (Relation{Source: a, Target: b, Kind: "references"}) {
		t.Fatalf("verified backlink: %+v %v", got, err)
	}
	links = []protocol.ResourceEdge{}
	stale := beginTraversal(t, q, AIContextScope{Refs: []protocol.ResourceRef{a}})
	got, err = s.TraverseAIContext(stale, allow)
	if err != nil || len(got.Nodes) != 1 || len(got.Edges) != 0 {
		t.Fatalf("stale backlink disclosed: %+v %v", got, err)
	}
}

func TestAIContextTraversalFailsClosed(t *testing.T) {
	for _, scenario := range []string{"revoked", "changed", "provider-denied", "host-denied"} {
		t.Run(scenario, func(t *testing.T) {
			s, _ := startService(t, t.TempDir())
			q, _ := aiContextFixture()
			q.Depth = 0
			p := newTestAIContextPolicy(t, t.Context(), q, AIContextScope{})
			a, err := p.Begin(q)
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			calls := 0
			_, err = s.AttachOwner(&lifecycle.Scope{}, q.Seed.Owner,
				func(_ context.Context, ref protocol.ResourceRef) (Resource, error) {
					calls++
					resource := Resource{Ref: ref, Title: "Original", Revision: "1"}
					if calls == 1 && scenario == "revoked" {
						p.Revoke()
					}
					if calls > 1 {
						switch scenario {
						case "changed":
							resource.Revision = "2"
						case "provider-denied":
							return Resource{}, ErrOwner
						}
					}
					return resource, nil
				})
			if err != nil {
				t.Fatal(err)
			}
			allow := func(protocol.ResourceRef) bool { return scenario != "host-denied" || calls == 0 }
			got, err := s.TraverseAIContext(a, allow)
			expected := ErrUnavailable
			if scenario == "revoked" || scenario == "host-denied" {
				expected = ErrAIContextAccess
			}
			if !errors.Is(err, expected) || len(got.Nodes) != 0 || len(got.Edges) != 0 {
				t.Fatalf("failed closed: %+v %v", got, err)
			}
		})
	}
}
