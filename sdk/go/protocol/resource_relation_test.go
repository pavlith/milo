package protocol

import (
	"encoding/json"
	"os"
	"testing"
)

func TestResourceRelationContract(t *testing.T) {
	data, err := os.ReadFile("testdata/resource-relations.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		Valid   []json.RawMessage
		Invalid []json.RawMessage
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	seen := map[ResourceRelation]bool{}
	for i, raw := range cases.Valid {
		var edge ResourceRelation
		if err := Decode(raw, &edge); err != nil || !edge.ValidFor(edge.Source) || edge.ValidFor(edge.Target) || seen[edge] {
			t.Fatalf("valid relation %d: %+v %v", i, edge, err)
		}
		seen[edge] = true
	}
	for i, raw := range cases.Invalid {
		var edge ResourceRelation
		if err := Decode(raw, &edge); err == nil && edge.Valid() {
			t.Fatalf("invalid relation %d: %+v", i, edge)
		}
	}
}

func TestResourceRelationSnapshots(t *testing.T) {
	source := ResourceRef{Owner: "example.notes", Type: "document", ID: "a"}
	edge := ResourceEdge{Target: ResourceRef{Owner: "example.tasks", Type: "task", ID: "b"}, Kind: "references"}
	empty := ResourceRelations{Source: source, Edges: []ResourceEdge{}}
	if !empty.ValidFor(source) || edge.Relation(source).Source != source {
		t.Fatal("empty snapshot or compact edge rejected")
	}
	for _, snapshot := range []ResourceRelations{
		{Source: source},
		{Source: edge.Target, Edges: []ResourceEdge{}},
		{Source: source, Edges: []ResourceEdge{edge, edge}},
		{Source: source, Edges: []ResourceEdge{{Target: source, Kind: "related"}}},
	} {
		if snapshot.ValidFor(source) {
			t.Fatalf("invalid snapshot: %+v", snapshot)
		}
	}
	req := ResourceRelationRequest{Source: source, Revision: "r1"}
	page := ResourceRelationPage{Source: source, Revision: "r1", Edges: []ResourceEdge{edge}}
	if !page.ValidFor(req) {
		t.Fatal("valid terminal page rejected")
	}
	for _, invalid := range []ResourceRelationPage{
		{Source: source, Revision: "other", Edges: []ResourceEdge{edge}},
		{Source: source, Revision: "r1", Edges: []ResourceEdge{edge}, Next: 1},
		{Source: source, Revision: "r1", Edges: []ResourceEdge{edge, edge}},
		{Source: source, Revision: "r1", Offset: 1, Edges: []ResourceEdge{edge}},
	} {
		if invalid.ValidFor(req) {
			t.Fatalf("invalid page: %+v", invalid)
		}
	}
}
