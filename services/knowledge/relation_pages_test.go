package knowledge

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestPagedRelationsReconcileOnlyCompleteRevision(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	source := protocol.ResourceRef{Owner: "example.notes", Type: "document", ID: "1"}
	target := protocol.ResourceRef{Owner: source.Owner, Type: "block", ID: "65"}
	revision := "1"
	mode := ""
	edges := []protocol.ResourceEdge{}
	for i := 1; i <= 65; i++ {
		edges = append(edges, protocol.ResourceEdge{Target: protocol.ResourceRef{Owner: source.Owner, Type: "block", ID: fmt.Sprint(i)}, Kind: "contains"})
	}
	_, err := s.AttachPagedProvider(&lifecycle.Scope{}, source.Owner,
		func(_ context.Context, ref protocol.ResourceRef) (Resource, error) {
			return Resource{Ref: ref, Title: ref.ID, Revision: revision}, nil
		}, func(_ context.Context, req protocol.ResourceRelationRequest) (protocol.ResourceRelationPage, error) {
			end := min(req.Offset+protocol.MaxResourceEdges, len(edges))
			page := protocol.ResourceRelationPage{Source: req.Source, Revision: req.Revision, Offset: req.Offset, Edges: append([]protocol.ResourceEdge{}, edges[req.Offset:end]...)}
			if end < len(edges) {
				page.Next = end
			}
			if req.Offset > 0 {
				switch mode {
				case "revision":
					page.Revision = "other"
				case "duplicate":
					page.Edges[0] = edges[0]
				case "cursor":
					page.Next = req.Offset
				case "late-change":
					revision = "2"
				}
			}
			return page, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	allow := func(protocol.ResourceRef) bool { return true }
	got, err := s.Inspect(ctx, source, true, allow)
	if err != nil || len(got.Outgoing) != 65 || !got.RelationsLoaded {
		t.Fatalf("complete snapshot: %d %v", len(got.Outgoing), err)
	}
	for _, failure := range []string{"revision", "duplicate", "cursor", "late-change"} {
		mode = failure
		revision = "1"
		if _, err := s.Inspect(ctx, source, true, allow); err == nil {
			t.Fatalf("accepted %s", failure)
		}
		index, err := s.Relations(ctx, source, Outgoing, 0, 100)
		if err != nil || len(index.Items) != 65 {
			t.Fatalf("failed refresh changed index: %d %v", len(index.Items), err)
		}
	}
	mode = ""
	revision = "1"
	if _, err := s.Inspect(ctx, source, true, func(ref protocol.ResourceRef) bool { return ref != target }); !errors.Is(err, ErrOwner) {
		t.Fatalf("authorization on later page: %v", err)
	}
	incoming, err := s.Backlinks(ctx, target, 0, allow)
	if err != nil || len(incoming.Items) != 1 || incoming.Items[0].Resource.Ref != source {
		t.Fatalf("verify later page: %+v %v", incoming, err)
	}
	edges = edges[:64]
	revision = "2"
	incoming, err = s.Backlinks(ctx, target, 0, allow)
	if err != nil || len(incoming.Items) != 0 || incoming.Incomplete {
		t.Fatalf("stale backlink: %+v %v", incoming, err)
	}
	if err := s.RefreshRelations(ctx, source, allow); err != nil {
		t.Fatal(err)
	}
	index, err := s.Relations(ctx, source, Outgoing, 0, 100)
	if err != nil || len(index.Items) != 64 {
		t.Fatalf("replacement: %+v %v", index, err)
	}
	edges = edges[:0]
	revision = "3"
	if err := s.RefreshRelations(ctx, source, allow); err != nil {
		t.Fatal(err)
	}
	index, err = s.Relations(ctx, source, Outgoing, 0, 100)
	if err != nil || len(index.Items) != 0 {
		t.Fatalf("empty snapshot: %+v %v", index, err)
	}
}
