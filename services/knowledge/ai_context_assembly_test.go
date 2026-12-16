package knowledge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func assemblyFixture() (AIContextRequest, AIContextResult) {
	q, r := aiContextFixture()
	q.Depth, q.MaxNodes, q.MaxEdges = 2, 8, 8
	a, b := q.Seed, r.Nodes[1].Resource.Ref
	c, d := b, b
	c.ID, d.ID = "c", "d"
	r.Nodes[1].Resource.Title = strings.Repeat("Б", 220)
	r.Nodes = append(r.Nodes,
		GraphNode{Resource: Resource{Ref: c, Title: "Near", Revision: "r3"}, Depth: 1},
		GraphNode{Resource: Resource{Ref: d, Title: "Far", Revision: "r4"}, Depth: 2})
	r.Edges = append(r.Edges,
		Relation{Source: a, Target: c, Kind: "references"},
		Relation{Source: b, Target: d, Kind: "contains"},
		Relation{Source: a, Target: b, Kind: "contains"},
		Relation{Source: c, Target: a, Kind: "references"})
	return q, r
}

func assemblyAccess(t *testing.T, q AIContextRequest, r AIContextResult) *AIContextAccess {
	t.Helper()
	var refs []protocol.ResourceRef
	for _, n := range r.Nodes {
		refs = append(refs, n.Resource.Ref)
	}
	p := newTestAIContextPolicy(t, context.Background(), q, AIContextScope{Refs: refs})
	a, err := p.Begin(q)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	return a
}

func TestAIContextAssemblyFullAndDeterministic(t *testing.T) {
	q, r := assemblyFixture()
	a := assemblyAccess(t, q, r)
	before, _ := json.Marshal(r)
	full, err := a.Assemble(r, MaxAIContextEstimatedTokens)
	if err != nil || !full.Result.ValidFor(q) || full.Result.Truncated ||
		len(full.Result.Nodes) != len(r.Nodes) || len(full.Result.Edges) != len(r.Edges) ||
		full.Bytes != len(full.JSON) || full.EstimatedTokens != EstimateAIContextTokens(full.Bytes) {
		t.Fatalf("full assembly: %+v %v", full, err)
	}
	after, _ := json.Marshal(r)
	if !bytes.Equal(before, after) {
		t.Fatal("candidate mutated")
	}
	slices.Reverse(r.Nodes[1:])
	slices.Reverse(r.Edges)
	shuffled, err := a.Assemble(r, MaxAIContextEstimatedTokens)
	if err != nil || !bytes.Equal(full.JSON, shuffled.JSON) {
		t.Fatal("assembly depends on input order")
	}
}

func TestAIContextAssemblyConnectedBudget(t *testing.T) {
	q, r := assemblyFixture()
	q.MaxBytes = 1024
	a := assemblyAccess(t, q, r)
	for _, budget := range []int{MaxAIContextEstimatedTokens, 270} {
		got, err := a.Assemble(r, budget)
		if err != nil || !got.Result.ValidFor(q) || !got.Result.Truncated ||
			got.Bytes > q.MaxBytes || got.EstimatedTokens > budget {
			t.Fatalf("bounded assembly: %+v %v", got, err)
		}
		if len(got.Result.Nodes) != 2 || got.Result.Nodes[1].Resource.Ref.ID != "c" {
			t.Fatalf("large parent and disconnected child should be omitted: %+v", got.Result.Nodes)
		}
	}
}

func TestAIContextAssemblyTokenAndSeedBudget(t *testing.T) {
	q, r := aiContextFixture()
	a := assemblyAccess(t, q, r)
	full, err := a.Assemble(r, MaxAIContextEstimatedTokens)
	if err != nil {
		t.Fatal(err)
	}
	seed := r
	seed.Nodes, seed.Edges, seed.Truncated = r.Nodes[:1], []Relation{}, true
	wire, _ := json.Marshal(seed)
	budget := EstimateAIContextTokens(len(wire))
	if budget >= full.EstimatedTokens {
		t.Fatal("fixture too small")
	}
	got, err := a.Assemble(r, budget)
	if err != nil || len(got.Result.Nodes) != 1 || len(got.Result.Edges) != 0 ||
		!got.Result.Truncated || got.EstimatedTokens > budget {
		t.Fatalf("token budget: %+v %v", got, err)
	}
	if got, err := a.Assemble(r, budget-1); !errors.Is(err, ErrAIContextBudget) || got.JSON != nil {
		t.Fatal("seed budget should fail closed")
	}

	q.MaxBytes = MinAIContextBytes
	r.Nodes[0].Resource.Title = strings.Repeat("<", 300)
	a = assemblyAccess(t, q, r)
	if got, err := a.Assemble(r, MaxAIContextEstimatedTokens); !errors.Is(err, ErrAIContextBudget) || got.JSON != nil {
		t.Fatal("oversized escaped seed must not be rewritten or disclosed")
	}
}

func TestAIContextAssemblyScopeAndDirection(t *testing.T) {
	q, r := aiContextFixture()
	p := newTestAIContextPolicy(t, context.Background(), q, AIContextScope{})
	a, err := p.Begin(q)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := a.Assemble(r, 1); !errors.Is(err, ErrAIContextAccess) || got.JSON != nil {
		t.Fatal("unauthorized candidate silently trimmed")
	}
	q.Direction = Incoming
	r.IncomingIndexed = true
	r.Edges[0].Source, r.Edges[0].Target = r.Edges[0].Target, r.Edges[0].Source
	r.Incomplete = true
	a = assemblyAccess(t, q, r)
	got, err := a.Assemble(r, MaxAIContextEstimatedTokens)
	if err != nil || !got.Result.ValidFor(q) || !got.Result.Incomplete || !got.Result.IncomingIndexed {
		t.Fatalf("incoming provenance: %+v %v", got, err)
	}
	a.Close()
	if got, err := a.Assemble(r, MaxAIContextEstimatedTokens); !errors.Is(err, ErrAIContextAccess) || got.JSON != nil {
		t.Fatal("cancelled grant assembled")
	}
}
