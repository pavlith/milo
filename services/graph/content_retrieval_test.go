package graph

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestContentRetrievalScopeRankAndBudget(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ref := func(id string) protocol.ResourceRef {
		return protocol.ResourceRef{Owner: "example.notes", Type: "block", ID: id}
	}
	a, b, c, denied := ref("a"), ref("b"), ref("c"), ref("denied")
	resources := map[protocol.ResourceRef]Resource{}
	for _, r := range []protocol.ResourceRef{a, b, c, denied} {
		resources[r] = Resource{Ref: r, Title: r.ID, Revision: "r1"}
	}
	resources[c] = Resource{Ref: c, Title: "Alpha match", Revision: "r1"}
	calls := []protocol.ResourceRef{}
	owner, err := s.AttachOwner(&lifecycle.Scope{}, a.Owner, func(_ context.Context, r protocol.ResourceRef) (Resource, error) {
		if r == denied {
			t.Fatal("unapproved resource resolved")
		}
		return resources[r], nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.AttachContent(func(_ context.Context, q protocol.ResourceContentRequest) (protocol.ResourceContent, error) {
		calls = append(calls, q.Ref)
		r, ok := protocol.BoundResourceContent(q, "notes", strings.Repeat("<界", 400), false)
		if !ok {
			t.Fatal("invalid fixture")
		}
		return r, nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, r := range []protocol.ResourceRef{a, b, c, denied} {
		if err := owner.Publish(t.Context(), resources[r]); err != nil {
			t.Fatal(err)
		}
	}
	q := AIContextRequest{Version: 1, Seed: a, Depth: 1, Direction: Outgoing, MaxNodes: 4, MaxEdges: 4, MaxBytes: 6000}
	access := beginTraversal(t, q, AIContextScope{Refs: []protocol.ResourceRef{b, c}})
	graph := AIContextResult{Version: 1, Seed: a, Nodes: []GraphNode{{Resource: resources[a]}, {Resource: resources[b], Depth: 1}, {Resource: resources[c], Depth: 1}}, Edges: []Relation{{Source: a, Target: b, Kind: "references"}, {Source: a, Target: c, Kind: "references"}}}
	assembly, err := access.Assemble(graph, 1000)
	if err != nil {
		t.Fatal(err)
	}
	grants := map[protocol.ResourceRef]*ContentApproval{}
	makeGrant := func(r protocol.ResourceRef) *ContentApproval {
		g, err := NewContentApproval(access.Context(), protocol.ResourceContentRequest{Version: 1, Ref: r, Revision: "r1", MaxBytes: 1024}, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(g.Revoke)
		return g
	}
	grants[a], grants[b], grants[c] = makeGrant(a), makeGrant(b), makeGrant(c)
	grants[denied] = makeGrant(denied)
	if _, err := s.AssembleContentContext(access, assembly, "Alpha", grants, 2048); !errors.Is(err, ErrAIContextAccess) {
		t.Fatal("foreign grant accepted", err)
	}
	delete(grants, denied)
	if len(calls) != 0 {
		t.Fatal("read before scope validation")
	}
	got, err := s.AssembleContentContext(access, assembly, "Alpha", grants, 2048)
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 3 || calls[0] != a || calls[1] != c || calls[2] != b {
		t.Fatalf("rank: %+v", calls)
	}
	if got.Bytes != len(got.JSON) || got.Bytes > q.MaxBytes || got.EstimatedTokens > 2048 || !got.Result.Truncated || len(got.Result.Contents) != 1 {
		t.Fatalf("budget or deduplication: %+v", got)
	}
	for _, item := range got.Result.Contents {
		if !utf8.ValidString(item.Text) || !item.Partial || item.Ref == denied || item.FragmentID != "notes" || item.Kind != "text" {
			t.Fatal("invalid excerpt", item)
		}
	}
	grants[a], grants[b], grants[c] = makeGrant(a), makeGrant(b), makeGrant(c)
	if _, err := s.AssembleContentContext(access, assembly, "Alpha", grants, 2048); !errors.Is(err, ErrAIContextAccess) {
		t.Fatal("content assembly reused", err)
	}
	access.Close()
	if _, err := s.AssembleContentContext(access, assembly, "Alpha", grants, 2048); !errors.Is(err, ErrAIContextAccess) {
		t.Fatal("revoked access accepted", err)
	}
}

func TestGraphContentApprovalsUseOnlyApprovedOutgoingDependencies(t *testing.T) {
	ref := func(owner, id string) protocol.ResourceRef {
		return protocol.ResourceRef{Owner: owner, Type: "record", ID: id}
	}
	a, b := ref("example.docs", "a"), ref("example.docs", "b")
	incoming, cross := ref(a.Owner, "incoming"), ref("example.other", "cross")
	q := AIContextRequest{Version: AIContextVersion, Seed: a, Depth: 1, Direction: Both, MaxNodes: 4, MaxEdges: 4, MaxBytes: 6000}
	access := beginTraversal(t, q, AIContextScope{Refs: []protocol.ResourceRef{b, incoming, cross}})
	nodes := []GraphNode{{Resource: Resource{Ref: a, Title: "A", Revision: "r1"}}}
	for _, scoped := range []protocol.ResourceRef{b, incoming, cross} {
		nodes = append(nodes, GraphNode{Resource: Resource{Ref: scoped, Title: "Related", Revision: "r2"}, Depth: 1})
	}
	graph := AIContextResult{Version: AIContextVersion, Seed: a, IncomingIndexed: true, Nodes: nodes, Edges: []Relation{
		{Source: a, Target: b, Kind: "references"},
		{Source: incoming, Target: a, Kind: "references"},
		{Source: a, Target: cross, Kind: "references"},
	}}
	assembly, err := access.Assemble(graph, 1000)
	if err != nil {
		t.Fatal(err)
	}
	grants, err := access.NewGraphContentApprovals(assembly, "")
	if err != nil {
		t.Fatal(err)
	}
	dependencies := grants[a].grant.request.Dependencies
	if len(dependencies) != 1 || dependencies[0] != (protocol.ResourceContentDependency{Ref: b, Revision: "r2"}) {
		t.Fatalf("unexpected dependency approval: %+v", dependencies)
	}
}

func TestMultiPassageAssemblyDeduplicatesContainedBlock(t *testing.T) {
	s, _ := startService(t,t.TempDir())
	doc := protocol.ResourceRef{Owner:"example.docs",Type:"document",ID:"doc"}
	block := protocol.ResourceRef{Owner:doc.Owner,Type:"block",ID:"block"}
	resources := map[protocol.ResourceRef]Resource{
		doc:{Ref:doc,Title:"Doc",Revision:"r1"},block:{Ref:block,Title:"Block",Revision:"r1"},
	}
	owner, err := s.AttachOwner(&lifecycle.Scope{},doc.Owner,func(_ context.Context,r protocol.ResourceRef)(Resource,error){return resources[r],nil})
	if err != nil {t.Fatal(err)}
	if err := owner.AttachContent(func(_ context.Context,q protocol.ResourceContentRequest)(protocol.ResourceContent,error){
		if q.Query != "match" || q.MaxFragments != protocol.MaxResourceContentFragments {t.Fatal("missing bounded passage request")}
		r,_ := protocol.BoundResourceContent(q,"block","match from block",false)
		if q.Ref == doc {
			r2,_ := protocol.BoundResourceContent(q,"another","additional match",false)
			r.Fragments = append(r.Fragments, r2.Fragments...)
		}
		return r,nil
	});err != nil {t.Fatal(err)}
	q := AIContextRequest{Version:1,Seed:doc,Depth:1,Direction:Outgoing,MaxNodes:2,MaxEdges:1,MaxBytes:6000}
	access := beginTraversal(t,q,AIContextScope{Refs:[]protocol.ResourceRef{block}})
	graph := AIContextResult{Version:1,Seed:doc,Nodes:[]GraphNode{{Resource:resources[doc]},{Resource:resources[block],Depth:1}},Edges:[]Relation{{Source:doc,Target:block,Kind:"contains"}}}
	assembly,err := access.Assemble(graph,1000)
	if err != nil {t.Fatal(err)}
	grants,err := access.NewGraphContentApprovals(assembly,"match")
	if err != nil {t.Fatal(err)}
	got,err := s.AssembleContentContext(access,assembly,"match",grants,2048)
	if err != nil {t.Fatal(err)}
	if len(got.Result.Contents) != 2 || got.Result.Contents[0].Ref != doc || got.Result.Contents[1].FragmentID != "another" ||
		got.Bytes != len(got.JSON) {t.Fatalf("unexpected assembly: %+v",got)}
}

func TestCompositeParentPassageDedupRequiresVerifiedDependency(t *testing.T){
 for _,claim:=range []bool{false,true}{t.Run(map[bool]string{false:"unproven",true:"verified"}[claim],func(t *testing.T){
  s,_:=startService(t,t.TempDir())
  record:=protocol.ResourceRef{Owner:"example.pages",Type:"record",ID:"record"};block:=protocol.ResourceRef{Owner:record.Owner,Type:"block",ID:"block"}
  resources:=map[protocol.ResourceRef]Resource{record:{Ref:record,Title:"Record",Revision:"4:2:p2"},block:{Ref:block,Title:"Block",Revision:"2"}}
  owner,err:=s.AttachOwner(&lifecycle.Scope{},record.Owner,func(_ context.Context,r protocol.ResourceRef)(Resource,error){return resources[r],nil});if err!=nil{t.Fatal(err)}
  if err=owner.AttachContent(func(_ context.Context,q protocol.ResourceContentRequest)(protocol.ResourceContent,error){
   text:="match second window";if q.Ref==record{text="match first window"}
   result,_:=protocol.BoundResourceContent(q,block.ID,text,true)
   if q.Ref==record&&claim{if len(q.Dependencies)!=1{t.Fatal("missing dependency grant")};result.Fragments[0].Dependencies=q.Dependencies}
   return result,nil
  });err!=nil{t.Fatal(err)}
  q:=AIContextRequest{Version:1,Seed:record,Depth:1,Direction:Outgoing,MaxNodes:2,MaxEdges:1,MaxBytes:6000}
  access:=beginTraversal(t,q,AIContextScope{Refs:[]protocol.ResourceRef{block}})
  graph:=AIContextResult{Version:1,Seed:record,Nodes:[]GraphNode{{Resource:resources[record]},{Resource:resources[block],Depth:1}},Edges:[]Relation{{Source:record,Target:block,Kind:"contains"}}}
  assembly,err:=access.Assemble(graph,1000);if err!=nil{t.Fatal(err)}
  grants,err:=access.NewGraphContentApprovals(assembly,"match");if err!=nil{t.Fatal(err)}
  got,err:=s.AssembleContentContext(access,assembly,"match",grants,2048);if err!=nil{t.Fatal(err)}
  expected:=2;if claim{expected=1}
  if len(got.Result.Contents)!=expected||got.Result.Contents[0].Ref!=record{t.Fatalf("unexpected dedup: %+v",got.Result.Contents)}
 })}
}
