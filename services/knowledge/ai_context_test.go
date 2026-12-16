package knowledge

import (
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func aiContextFixture() (AIContextRequest, AIContextResult) {
	a := protocol.ResourceRef{Owner: "example.notes", Type: "document", ID: "a"}
	b := protocol.ResourceRef{Owner: "example.tasks", Type: "task", ID: "b"}
	q := AIContextRequest{Version: 1, Seed: a, Depth: 1, Direction: Outgoing, MaxNodes: 4, MaxEdges: 4, MaxBytes: 4096}
	r := AIContextResult{Version: 1, Seed: a,
		Nodes: []GraphNode{{Resource: Resource{Ref: a, Title: "Note", Revision: "r1"}}, {Resource: Resource{Ref: b, Title: "Task", Revision: "r2"}, Depth: 1}},
		Edges: []Relation{{Source: a, Target: b, Kind: "references"}}}
	return q, r
}

func TestAIContextRequestLimits(t *testing.T) {
	q, _ := aiContextFixture()
	if !q.Valid() { t.Fatal("valid request rejected") }
	for _, change := range []func(*AIContextRequest){
		func(q *AIContextRequest) { q.Version = 2 },
		func(q *AIContextRequest) { q.Depth = 3 },
		func(q *AIContextRequest) { q.Depth = -1 },
		func(q *AIContextRequest) { q.MaxNodes = 33 },
		func(q *AIContextRequest) { q.MaxEdges = 65 },
		func(q *AIContextRequest) { q.MaxBytes = 12001 },
		func(q *AIContextRequest) { q.MaxBytes = 0 },
		func(q *AIContextRequest) { q.Direction = "all" },
		func(q *AIContextRequest) { q.Seed.ID = "bad/id" },
	} {
		bad := q
		change(&bad)
		if bad.Valid() { t.Fatalf("invalid request accepted: %+v", bad) }
	}
}

func TestAIContextProvenance(t *testing.T) {
	q, r := aiContextFixture()
	if _, err := EncodeAIContext(q, r); err != nil { t.Fatal(err) }
	r.Edges = append(r.Edges, Relation{Source: q.Seed, Target: r.Nodes[1].Resource.Ref, Kind: "contains"})
	if !r.ValidFor(q) { t.Fatal("distinct predicates rejected") }
	for _, change := range []func(*AIContextResult){
		func(r *AIContextResult) { r.Version = 2 },
		func(r *AIContextResult) { r.IncomingIndexed = true },
		func(r *AIContextResult) { r.Nodes = append(r.Nodes, r.Nodes[0]) },
		func(r *AIContextResult) { r.Nodes[1].Depth = 0 },
		func(r *AIContextResult) { r.Nodes[1].Resource.Title = "" },
		func(r *AIContextResult) { r.Edges = nil },
		func(r *AIContextResult) { r.Edges = []Relation{} },
		func(r *AIContextResult) { r.Edges = append(r.Edges, r.Edges[0]) },
		func(r *AIContextResult) { r.Edges[0].Target.ID = "unknown" },
		func(r *AIContextResult) { r.Edges[0].Source, r.Edges[0].Target = r.Edges[0].Target, r.Edges[0].Source },
	} {
		q, bad := aiContextFixture()
		change(&bad)
		if bad.ValidFor(q) { t.Fatalf("invalid result accepted: %+v", bad) }
	}
	q, r = aiContextFixture()
	q.Direction = Incoming
	r.IncomingIndexed = true
	r.Edges[0].Source, r.Edges[0].Target = r.Edges[0].Target, r.Edges[0].Source
	if !r.ValidFor(q) { t.Fatal("valid incoming relation rejected") }
	q.Depth = 0
	r.Nodes = r.Nodes[:1]
	r.Edges = []Relation{}
	if !r.ValidFor(q) { t.Fatal("seed-only context rejected") }
}

func TestAIContextActualWireBudget(t *testing.T) {
	q, r := aiContextFixture()
	q.MaxBytes = MinAIContextBytes
	r.Nodes[0].Resource.Title = strings.Repeat("<", 300)
	if !r.ValidFor(q) { t.Fatal("projection should be valid") }
	if data, err := EncodeAIContext(q, r); err == nil || data != nil {
		t.Fatal("escaped JSON exceeded the budget")
	}
}
