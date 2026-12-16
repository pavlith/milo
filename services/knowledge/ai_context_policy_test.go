package knowledge

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func newTestAIContextPolicy(t *testing.T, parent context.Context, q AIContextRequest, scope AIContextScope) *AIContextPolicy {
	t.Helper()
	p, err := NewAIContextPolicy(parent, q, scope, MaxAIContextLifetime)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Revoke)
	return p
}

func TestAIContextPolicyDefaultDeny(t *testing.T) {
	q, result := aiContextFixture()
	p := newTestAIContextPolicy(t, context.Background(), q, AIContextScope{})
	access, err := p.Begin(q)
	if err != nil {
		t.Fatal(err)
	}
	defer access.Close()
	b := result.Nodes[1].Resource.Ref
	if !access.Allows(q.Seed, AIContextMetadata) || access.Allows(b, AIContextMetadata) ||
		access.Allows(q.Seed, AIContextContent) || access.Allows(q.Seed, "unknown") {
		t.Fatal("seed-only grant widened")
	}
	if data, err := access.Encode(result); data != nil || !errors.Is(err, ErrAIContextAccess) {
		t.Fatal("unapproved endpoint disclosed")
	}
	result.Nodes = result.Nodes[:1]
	result.Edges = []Relation{}
	if _, err := access.Encode(result); err != nil {
		t.Fatal(err)
	}
}

func TestAIContextPolicyRelationsRequirePositiveApprovedDepth(t *testing.T) {
	q, _ := aiContextFixture()
	q.Depth = 0
	p := newTestAIContextPolicy(t, t.Context(), q, AIContextScope{})
	access, err := p.Begin(q)
	if err != nil {
		t.Fatal(err)
	}
	defer access.Close()
	if !access.Allows(q.Seed, AIContextMetadata) || access.Allows(q.Seed, AIContextRelations) {
		t.Fatal("metadata-only access granted relations")
	}
}

func TestAIContextPolicyExactScopeAndCopy(t *testing.T) {
	q, result := aiContextFixture()
	b := result.Nodes[1].Resource.Ref
	pair := AIContextTypeScope{Owner: "example.docs", Type: "block"}
	scope := AIContextScope{Refs: []protocol.ResourceRef{b}, Types: []AIContextTypeScope{pair}}
	p := newTestAIContextPolicy(t, context.Background(), q, scope)
	scope.Refs[0].ID = "injected"
	scope.Types[0].Type = "document"
	access, err := p.Begin(q)
	if err != nil {
		t.Fatal(err)
	}
	defer access.Close()
	if _, err := access.Encode(result); err != nil {
		t.Fatal(err)
	}
	allowed := protocol.ResourceRef{Owner: pair.Owner, Type: pair.Type, ID: "x"}
	if !access.Allows(allowed, AIContextMetadata) {
		t.Fatal("approved exact owner/type rejected")
	}
	for _, ref := range []protocol.ResourceRef{
		{Owner: b.Owner, Type: b.Type, ID: "injected"},
		{Owner: b.Owner, Type: b.Type, ID: "other"},
		{Owner: pair.Owner, Type: "document", ID: "x"},
		{Owner: "other.docs", Type: pair.Type, ID: "x"},
		{Owner: pair.Owner, Type: pair.Type, ID: "bad/id"},
	} {
		if access.Allows(ref, AIContextMetadata) {
			t.Fatalf("scope widened: %+v", ref)
		}
	}
	if access.Allows(allowed, AIContextContent) || access.Allows(b, AIContextContent) {
		t.Fatal("metadata approval granted content")
	}
}

func TestAIContextPolicyExactRequestAndOneUse(t *testing.T) {
	q, _ := aiContextFixture()
	p := newTestAIContextPolicy(t, context.Background(), q, AIContextScope{})
	for _, change := range []func(*AIContextRequest){
		func(q *AIContextRequest) { q.Depth = 0 },
		func(q *AIContextRequest) { q.Direction = Both },
		func(q *AIContextRequest) { q.MaxBytes++ },
		func(q *AIContextRequest) { q.MaxNodes++ },
		func(q *AIContextRequest) { q.MaxEdges++ },
		func(q *AIContextRequest) { q.Seed.ID = "other" },
	} {
		other := q
		change(&other)
		if a, err := p.Begin(other); a != nil || !errors.Is(err, ErrAIContextAccess) {
			t.Fatal("different request accepted")
		}
	}
	copyOfPolicy := *p
	var wg sync.WaitGroup
	var successes atomic.Int32
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a, err := copyOfPolicy.Begin(q)
			if err == nil && a != nil {
				successes.Add(1)
			}
		}()
	}
	wg.Wait()
	if successes.Load() != 1 {
		t.Fatalf("expected one successful claim, got %d", successes.Load())
	}
	if a, err := p.Begin(q); a != nil || !errors.Is(err, ErrAIContextAccess) {
		t.Fatal("approval reused")
	}
}

func TestAIContextPolicyRevocationCancellationAndExpiry(t *testing.T) {
	q, result := aiContextFixture()
	result.Nodes = result.Nodes[:1]
	result.Edges = []Relation{}
	for _, end := range []string{"revoke", "parent", "close", "expiry"} {
		t.Run(end, func(t *testing.T) {
			parent, cancel := context.WithCancel(context.Background())
			defer cancel()
			lifetime := MaxAIContextLifetime
			if end == "expiry" {
				lifetime = 100 * time.Millisecond
			}
			p, err := NewAIContextPolicy(parent, q, AIContextScope{}, lifetime)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Revoke()
			a, err := p.Begin(q)
			if err != nil {
				t.Fatal(err)
			}
			switch end {
			case "revoke":
				p.Revoke()
			case "parent":
				cancel()
			case "close":
				a.Close()
			}
			select {
			case <-a.Context().Done():
			case <-time.After(2 * time.Second):
				t.Fatal("grant did not cancel")
			}
			if a.Allows(q.Seed, AIContextMetadata) {
				t.Fatal("expired or revoked grant still active")
			}
			if data, err := a.Encode(result); data != nil || !errors.Is(err, ErrAIContextAccess) {
				t.Fatal("disclosure after cancellation")
			}
		})
	}
}

func TestAIContextPolicyRejectsInvalidScopeAndZeroHandles(t *testing.T) {
	q, _ := aiContextFixture()
	for _, scope := range []AIContextScope{
		{Refs: []protocol.ResourceRef{{}}},
		{Refs: []protocol.ResourceRef{q.Seed, q.Seed}},
		{Types: []AIContextTypeScope{{Owner: q.Seed.Owner, Type: "*"}}},
		{Types: []AIContextTypeScope{{Owner: "*", Type: q.Seed.Type}}},
		{Types: make([]AIContextTypeScope, MaxAIContextScopeTypes+1)},
	} {
		if p, err := NewAIContextPolicy(context.Background(), q, scope, MaxAIContextLifetime); p != nil || !errors.Is(err, ErrInvalid) {
			t.Fatal("invalid scope accepted")
		}
	}
	for _, lifetime := range []time.Duration{0, -time.Second, MaxAIContextLifetime + time.Second} {
		if p, err := NewAIContextPolicy(context.Background(), q, AIContextScope{}, lifetime); p != nil || !errors.Is(err, ErrInvalid) {
			t.Fatal("invalid lifetime accepted")
		}
	}
	var p AIContextPolicy
	var a AIContextAccess
	if _, err := p.Begin(q); !errors.Is(err, ErrAIContextAccess) {
		t.Fatal("zero policy allowed")
	}
	if a.Allows(q.Seed, AIContextMetadata) || a.Context().Err() == nil {
		t.Fatal("zero access allowed")
	}
	p.Revoke()
	a.Close()
}
