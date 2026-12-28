package graph

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestResourceNeighborsLivePages(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	source := protocol.ResourceRef{Owner: "example.notes", Type: "document", ID: "a"}
	target := func(i int) protocol.ResourceRef { return protocol.ResourceRef{Owner: "example.files", Type: "entry", ID: fmt.Sprintf("%02d", i)} }
	edges := []protocol.ResourceEdge{}
	for i:=0; i<10; i++ { edges = append(edges, protocol.ResourceEdge{Target: target(i), Kind:"references"}) }
	_, err := s.AttachProvider(&lifecycle.Scope{}, source.Owner, func(_ context.Context, ref protocol.ResourceRef) (Resource,error) {
		return Resource{Ref:ref, Title:"Source", Revision:"1"},nil
	}, func(context.Context, protocol.ResourceRef) (protocol.ResourceRelations,error) {
		return protocol.ResourceRelations{Source:source, Edges:edges},nil
	})
	if err != nil { t.Fatal(err) }
	_, err = s.AttachOwner(&lifecycle.Scope{}, target(0).Owner, func(_ context.Context, ref protocol.ResourceRef) (Resource,error) {
		if ref == target(1) { return Resource{},ErrNotFound }
		if ref == target(2) { return Resource{},ErrUnavailable }
		return Resource{Ref:ref,Title:ref.ID},nil
	})
	if err != nil { t.Fatal(err) }
	allow := func(ref protocol.ResourceRef) bool { return ref != target(3) }
	query := protocol.ResourceNeighborQuery{Ref:source,Direction:"outgoing"}
	page,err := s.ResourceNeighbors(ctx,query,allow)
	if err != nil || !page.ValidFor(query) || len(page.Items)!=5 || page.Next!=8 || !page.Incomplete {
		t.Fatalf("first page: %+v %v",page,err)
	}
	query.After,query.Snapshot = page.Next,page.Snapshot
filtered:=query
filtered.Kind="references"
if _,err:=s.ResourceNeighbors(ctx,filtered,allow); !errors.Is(err,ErrUnavailable){t.Fatal("cursor reused across filters")}
filtered.After,filtered.Snapshot=0,""
filtered.Kind="mention"
if empty,err:=s.ResourceNeighbors(ctx,filtered,allow);err!=nil || len(empty.Items)!=0 || empty.Next!=0 {t.Fatal(empty,err)}
	page,err = s.ResourceNeighbors(ctx,query,allow)
	if err != nil || len(page.Items)!=2 || page.Next!=0 || page.Incomplete {
		t.Fatalf("last page: %+v %v",page,err)
	}
	edges = edges[:9]
	if _,err:=s.ResourceNeighbors(ctx,query,allow); !errors.Is(err,ErrUnavailable) {
		t.Fatalf("changed snapshot accepted: %v",err)
	}
	index,err:=s.Relations(ctx,source,Outgoing,0,10)
	if err!=nil || len(index.Items)!=0 { t.Fatalf("read mutated index: %+v %v",index,err) }
	if _,err:=s.ResourceNeighbors(ctx,protocol.ResourceNeighborQuery{Ref:source,Direction:"incoming"},func(protocol.ResourceRef)bool{return false}); !errors.Is(err,ErrOwner) {
		t.Fatalf("denied seed: %v",err)
	}
}

func TestResourceNeighborsIncoming(t *testing.T) {
	s,_:=startService(t,t.TempDir())
	ctx:=t.Context()
	a:=protocol.ResourceRef{Owner:"example.notes",Type:"block",ID:"a"}
	b:=protocol.ResourceRef{Owner:"example.files",Type:"entry",ID:"b"}
	publishResource(t,s,b)
	edges:=[]protocol.ResourceEdge{{Target:b,Kind:"references"}}
	_,err:=s.AttachProvider(&lifecycle.Scope{},a.Owner,func(context.Context,protocol.ResourceRef)(Resource,error){
		return Resource{Ref:a,Title:"Live source"},nil
	},func(context.Context,protocol.ResourceRef)(protocol.ResourceRelations,error){
		return protocol.ResourceRelations{Source:a,Edges:edges},nil
	})
	if err!=nil { t.Fatal(err) }
	allow:=func(protocol.ResourceRef)bool{return true}
	q:=protocol.ResourceNeighborQuery{Ref:b,Direction:"incoming"}
	page,err:=s.ResourceNeighbors(ctx,q,allow)
	if err!=nil || !page.Indexed || len(page.Items)!=0 { t.Fatalf("unindexed: %+v %v",page,err) }
	if err:=s.RefreshRelations(ctx,a,allow); err!=nil {t.Fatal(err)}
	page,err=s.ResourceNeighbors(ctx,q,allow)
	if err!=nil || !page.ValidFor(q) || len(page.Items)!=1 || page.Items[0].Relation.Source!=a || page.Items[0].Relation.Target!=b {
		t.Fatalf("indexed: %+v %v",page,err)
	}
	edges=[]protocol.ResourceEdge{}
	page,err=s.ResourceNeighbors(ctx,q,allow)
	if err!=nil || len(page.Items)!=0 {t.Fatalf("stale edge: %+v %v",page,err)}
}
