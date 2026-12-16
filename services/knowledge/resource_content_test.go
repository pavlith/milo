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
	if err != nil { t.Fatal(err) }
	t.Cleanup(func(){ _ = scope.Close(context.Background()) })
	calls := 0
	if err := owner.AttachContent(func(_ context.Context, req protocol.ResourceContentRequest) (protocol.ResourceContent, error) {
		calls++
		r, _ := protocol.BoundResourceContent(req, "owned text", false)
		return r, nil
	}); err != nil { t.Fatal(err) }
	allow := func(protocol.ResourceRef) bool { return true }
	newGrant := func() *ContentApproval {
		a, err := NewContentApproval(t.Context(), q, time.Minute)
		if err != nil { t.Fatal(err) }
		t.Cleanup(a.Revoke)
		return a
	}
	a := newGrant()
	bad := q; bad.MaxBytes++
	if _, err := s.ReadResourceContent(a,bad,allow); !errors.Is(err,ErrAIContextAccess) { t.Fatal(err) }
	if _, err := s.ReadResourceContent(a,q,func(protocol.ResourceRef)bool{return false}); !errors.Is(err,ErrAIContextAccess) { t.Fatal(err) }
	if calls != 0 { t.Fatal("unauthorized provider call") }
	got, err := s.ReadResourceContent(a,q,allow)
	if err != nil || got.Text != "owned text" { t.Fatalf("%+v %v",got,err) }
	copy := *a
	if _, err := s.ReadResourceContent(&copy,q,allow); !errors.Is(err,ErrAIContextAccess) { t.Fatal("replayed grant") }
	resource.Revision = "r2"
	if _, err := s.ReadResourceContent(newGrant(),q,allow); !errors.Is(err,ErrUnavailable) { t.Fatal("stale revision accepted") }
	a = newGrant(); a.Revoke()
	if _, err := s.ReadResourceContent(a,q,allow); !errors.Is(err,ErrAIContextAccess) { t.Fatal("revoked grant accepted") }
	if calls != 1 { t.Fatalf("provider calls: %d", calls) }
}
