package knowledge

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestResourceContentApprovalAndLiveRevision(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ref := protocol.ResourceRef{Owner: "example.docs", Type: "block", ID: "1"}
	q := protocol.ResourceContentRequest{Version: 1, Ref: ref, Revision: "r1", MaxBytes: 64}
	resource := Resource{Ref: ref, Title: "Note", Revision: "r1"}
	scope := &lifecycle.Scope{}
	owner, err := s.AttachOwner(scope, ref.Owner, func(context.Context, protocol.ResourceRef) (Resource, error) { return resource, nil })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = scope.Close(context.Background()) })
	calls := 0
	if err := owner.AttachContent(func(_ context.Context, req protocol.ResourceContentRequest) (protocol.ResourceContent, error) {
		calls++
		r, _ := protocol.BoundResourceContent(req, "body", "owned text", false)
		return r, nil
	}); err != nil {
		t.Fatal(err)
	}
	allow := func(protocol.ResourceRef) bool { return true }
	newGrant := func() *ContentApproval {
		a, err := NewContentApproval(t.Context(), q, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(a.Revoke)
		return a
	}
	a := newGrant()
	bad := q
	bad.MaxBytes++
	if _, err := s.readResourceContent(t.Context(), a, bad, allow); !errors.Is(err, ErrAIContextAccess) {
		t.Fatal(err)
	}
	if _, err := s.readResourceContent(t.Context(), a, q, func(protocol.ResourceRef) bool { return false }); !errors.Is(err, ErrAIContextAccess) {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatal("unauthorized provider call")
	}
	got, err := s.readResourceContent(t.Context(), a, q, allow)
	if err != nil || got.Fragments[0].Text != "owned text" {
		t.Fatalf("%+v %v", got, err)
	}
	copy := *a
	if _, err := s.readResourceContent(t.Context(), &copy, q, allow); !errors.Is(err, ErrAIContextAccess) {
		t.Fatal("replayed grant")
	}
	resource.Revision = "r2"
	if _, err := s.readResourceContent(t.Context(), newGrant(), q, allow); !errors.Is(err, ErrUnavailable) {
		t.Fatal("stale revision accepted")
	}
	a = newGrant()
	a.Revoke()
	if _, err := s.readResourceContent(t.Context(), a, q, allow); !errors.Is(err, ErrAIContextAccess) {
		t.Fatal("revoked grant accepted")
	}
	if calls != 1 {
		t.Fatalf("provider calls: %d", calls)
	}
}

func TestResourceContentDependenciesCheckedBeforeAndAfterProviderRead(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	source := protocol.ResourceRef{Owner: "example.docs", Type: "record", ID: "first"}
	target := protocol.ResourceRef{Owner: source.Owner, Type: source.Type, ID: "second"}
	dependency := protocol.ResourceContentDependency{Ref: target, Revision: "r2"}
	q := protocol.ResourceContentRequest{
		Version: protocol.ResourceContentVersion, Ref: source, Revision: "r1", MaxBytes: 64,
		Dependencies: []protocol.ResourceContentDependency{dependency},
	}
	targetRevision := dependency.Revision
	owner, err := s.AttachOwner(&lifecycle.Scope{}, source.Owner, func(_ context.Context, ref protocol.ResourceRef) (Resource, error) {
		if ref == source {
			return Resource{Ref: ref, Title: "Source", Revision: q.Revision}, nil
		}
		return Resource{Ref: ref, Title: "Target", Revision: targetRevision}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	changeDuringRead := false
	if err := owner.AttachContent(func(_ context.Context, q protocol.ResourceContentRequest) (protocol.ResourceContent, error) {
		calls++
		content, _ := protocol.BoundResourceContent(q, "body", "rollup", false)
		content.Fragments[0].Dependencies = []protocol.ResourceContentDependency{dependency}
		if changeDuringRead {
			targetRevision = "stale"
		}
		return content, nil
	}); err != nil {
		t.Fatal(err)
	}
	newGrant := func() *ContentApproval {
		grant, err := NewContentApproval(t.Context(), q, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(grant.Revoke)
		return grant
	}
	grant := newGrant()
	q.Dependencies[0].Revision = "changed"
	allow := func(protocol.ResourceRef) bool { return true }
	if _, err := s.readResourceContent(t.Context(), grant, q, allow); !errors.Is(err, ErrAIContextAccess) {
		t.Fatal("changed approval accepted", err)
	}
	q.Dependencies[0] = dependency
	if _, err := s.readResourceContent(t.Context(), newGrant(), q, func(ref protocol.ResourceRef) bool { return ref == source }); !errors.Is(err, ErrAIContextAccess) {
		t.Fatal("unapproved dependency accepted", err)
	}
	targetRevision = "stale"
	if _, err := s.readResourceContent(t.Context(), newGrant(), q, allow); !errors.Is(err, ErrUnavailable) || calls != 0 {
		t.Fatal("stale dependency reached provider", err, calls)
	}
	targetRevision = dependency.Revision
	changeDuringRead = true
	if _, err := s.readResourceContent(t.Context(), newGrant(), q, allow); !errors.Is(err, ErrUnavailable) || calls != 1 {
		t.Fatal("changed dependency escaped provider", err, calls)
	}
	targetRevision = dependency.Revision
	changeDuringRead = false
	content, err := s.readResourceContent(t.Context(), newGrant(), q, allow)
	if err != nil || len(content.Fragments[0].Dependencies) != 1 || content.Fragments[0].Dependencies[0] != dependency {
		t.Fatal("valid dependency lost from content", content, err)
	}
}

// Even a successful provider callback is not sufficient authorization.
// Exercise invalidations during the read, not only before it starts.
func TestContentReadRejectsProviderResultAfterInvalidation(t *testing.T) {
	for _, name := range []string{"revoked", "permission", "cancelled", "deleted", "revision", "deactivated", "replaced"} {
		t.Run(name, func(t *testing.T) {
			s, _ := startService(t, t.TempDir())
			ref := protocol.ResourceRef{Owner: "example.docs", Type: "block", ID: "a"}
			q := protocol.ResourceContentRequest{Version: 1, Ref: ref, Revision: "r1", MaxBytes: 64, MaxFragments: 2, Query: "private"}
			resource := Resource{Ref: ref, Title: "Note", Revision: "r1"}
			scope := &lifecycle.Scope{}
			deleted, allowed := false, true
			resolve := func(context.Context, protocol.ResourceRef) (Resource, error) {
				if deleted {
					return Resource{}, ErrNotFound
				}
				return resource, nil
			}
			owner, err := s.AttachOwner(scope, ref.Owner, resolve)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = scope.Close(context.Background()) })
			parent, cancel := context.WithCancel(t.Context())
			defer cancel()
			grant, err := NewContentApproval(parent, q, time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			defer grant.Revoke()
			calls := 0
			if err := owner.AttachContent(func(_ context.Context, req protocol.ResourceContentRequest) (protocol.ResourceContent, error) {
				calls++
				first, _ := protocol.BoundResourceContent(req, "first", "private text", false)
				second, _ := protocol.BoundResourceFragment(req, "second", "private tail", false)
				first.Fragments = append(first.Fragments, second)
				switch name {
				case "revoked":
					grant.Revoke()
				case "permission":
					allowed = false
				case "cancelled":
					cancel()
				case "deleted":
					deleted = true
				case "revision":
					resource.Revision = "r2"
				case "deactivated", "replaced":
					if err := scope.Close(context.Background()); err != nil {
						t.Fatal(err)
					}
					if name == "replaced" {
						replacement := &lifecycle.Scope{}
						t.Cleanup(func() { _ = replacement.Close(context.Background()) })
						if _, err := s.AttachOwner(replacement, ref.Owner, resolve); err != nil {
							t.Fatal(err)
						}
					}
				}
				return first, nil
			}); err != nil {
				t.Fatal(err)
			}
			authorize := func(r protocol.ResourceRef) bool { return allowed && r == ref }
			got, err := s.readResourceContent(t.Context(), grant, q, authorize)
			if err == nil || got.Supported || len(got.Fragments) != 0 || calls != 1 {
				t.Fatalf("invalidated content escaped: %+v, %v, calls=%d", got, err, calls)
			}
			if _, err := s.readResourceContent(t.Context(), grant, q, authorize); !errors.Is(err, ErrAIContextAccess) {
				t.Fatalf("failed grant replay accepted: %v", err)
			}
		})
	}
}

func TestContentReadRejectsMalformedFragments(t *testing.T) {
	for _, name := range []string{"foreign", "stale", "duplicate", "kind", "overflow", "unsupported", "dependency", "position"} {
		t.Run(name, func(t *testing.T) {
			s, _ := startService(t, t.TempDir())
			ref := protocol.ResourceRef{Owner: "example.docs", Type: "block", ID: "a"}
			q := protocol.ResourceContentRequest{Version: 1, Ref: ref, Revision: "r1", MaxBytes: 32, MaxFragments: 2}
			scope := &lifecycle.Scope{}
			t.Cleanup(func() { _ = scope.Close(context.Background()) })
			owner, err := s.AttachOwner(scope, ref.Owner, func(context.Context, protocol.ResourceRef) (Resource, error) {
				return Resource{Ref: ref, Title: "Note", Revision: q.Revision}, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := owner.AttachContent(func(_ context.Context, req protocol.ResourceContentRequest) (protocol.ResourceContent, error) {
				first, _ := protocol.BoundResourceContent(req, "first", "allowed", false)
				second, _ := protocol.BoundResourceFragment(req, "second", "private", false)
				switch name {
				case "foreign":
					first.Ref.ID = "unapproved"
				case "stale":
					first.Revision = "old"
				case "duplicate":
					second.FragmentID = first.Fragments[0].FragmentID
				case "kind":
					second.Kind = "html"
				case "overflow":
					second.Text = "界界界界界界界界界界"
				case "unsupported":
					first.Supported = false
				case "dependency":
					second.Dependencies = []protocol.ResourceContentDependency{{Ref: protocol.ResourceRef{Owner: ref.Owner, Type: ref.Type, ID: "unapproved"}, Revision: "r1"}}
				case "position":
					position := -1
					second.Position = &position
				}
				first.Fragments = append(first.Fragments, second)
				return first, nil
			}); err != nil {
				t.Fatal(err)
			}
			grant, err := NewContentApproval(t.Context(), q, time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			defer grant.Revoke()
			got, err := s.readResourceContent(t.Context(), grant, q, func(r protocol.ResourceRef) bool { return r == ref })
			if !errors.Is(err, ErrInvalid) || got.Supported || len(got.Fragments) != 0 {
				t.Fatalf("malformed provider response escaped: %+v, %v", got, err)
			}
		})
	}
}
