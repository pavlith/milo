package knowledge

import (
	"context"
	"errors"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestSearchTitlesLiveVerification(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	calls := map[string]int{}
	owner, err := s.AttachOwner(&lifecycle.Scope{}, "example.notes", func(_ context.Context, r protocol.ResourceRef) (Resource, error) {
		calls[r.ID]++
		if r.ID == "missing" {
			return Resource{}, ErrNotFound
		}
		title := "Project 100%"
		if r.ID == "changed" {
			title = "Other"
		}
		return Resource{Ref: r, Title: title, Revision: "2"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"good", "missing", "changed", "denied"} {
		r := protocol.ResourceRef{Owner: "example.notes", Type: "document", ID: id}
		if err := owner.Publish(ctx, Resource{Ref: r, Title: "Project 100%", Revision: "1"}); err != nil {
			t.Fatal(err)
		}
	}
	allow := func(r protocol.ResourceRef) bool { return r.ID != "denied" }
	got, err := s.SearchTitles(ctx, "100%", 25, allow)
	if err != nil || len(got.Items) != 1 || got.Items[0].Resource.Ref.ID != "good" || got.Items[0].Resource.Revision != "2" || !got.Incomplete || calls["denied"] != 0 {
		t.Fatalf("search: %+v %v calls=%v", got, err, calls)
	}
	got, err = s.SearchTitles(ctx, "_", 25, allow)
	if err != nil || len(got.Items) != 0 {
		t.Fatalf("literal query: %+v %v", got, err)
	}
	if _, err := s.SearchTitles(ctx, " ", 25, allow); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid query: %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.SearchTitles(canceled, "Project", 25, allow); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}

func TestSearchTitlesDoesNotUseBodyMatches(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	published := map[string]string{"title": "План проекта", "closed": "Письмо"}
	owner, err := s.AttachOwner(&lifecycle.Scope{}, "example.notes", func(_ context.Context, ref protocol.ResourceRef) (Resource, error) {
		return Resource{Ref: ref, Title: published[ref.ID], Revision: "r1"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.AttachSearchContent(func(_ context.Context, q protocol.ResourceSearchContentRequest) (protocol.ResourceSearchContent, error) {
		return protocol.ResourceSearchContent{Ref: q.Ref, Revision: q.Revision, Supported: true, Text: "ПРОЕКТА ПЛАН"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	for id, title := range published {
		ref := protocol.ResourceRef{Owner: "example.notes", Type: "document", ID: id}
		if err := owner.Publish(ctx, Resource{Ref: ref, Title: title, Revision: "r1"}); err != nil {
			t.Fatal(err)
		}
		if ok, err := s.RefreshSearchContent(ctx, ref, protocol.ResourceRef.Valid); err != nil || !ok {
			t.Fatalf("refresh %s: %v", id, err)
		}
	}
	full, err := s.SearchFullText(ctx, "ПРОЕКТА ПЛАН", 12, protocol.ResourceRef.Valid)
	if err != nil || len(full.Items) != 2 {
		t.Fatalf("full-text discovery: %+v, %v", full, err)
	}
	metadata, err := s.SearchTitles(ctx, "ПРОЕКТА ПЛАН", 12, protocol.ResourceRef.Valid)
	if err != nil || len(metadata.Items) != 1 || metadata.Items[0].Resource.Ref.ID != "title" ||
		metadata.Items[0].Match != "title" || metadata.Items[0].Snippet != "" {
		t.Fatalf("title discovery: %+v, %v", metadata, err)
	}
}
