package data

import (
	"context"
	"errors"
	"github.com/pavlith/milo/core/lifecycle"
	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/protocol"
	"testing"
)

func TestProviderLeaseAndUserOnlyDiscovery(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	var scope lifecycle.Scope
	entered := make(chan struct{})
	metadata := dataapi.ProviderMetadata{ID: "test.provider/item", Owner: "test.provider", ResourceType: "item", Title: "Items", TitleRU: "Объекты", Search: true}
	if err := s.RegisterProvider(&scope, Provider{Metadata: metadata, Search: func(ctx context.Context, _ string, _ int) ([]dataapi.ProviderRecord, error) {
		close(entered)
		<-ctx.Done()
		return nil, ctx.Err()
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListProviders(ctx, "untrusted.plugin"); !errors.Is(err, ErrPermission) {
		t.Fatalf("plugin discovered providers: %v", err)
	}
	if _, err := s.ProviderSearch(ctx, "untrusted.plugin", metadata.ID, "x", 10); !errors.Is(err, ErrPermission) {
		t.Fatalf("plugin search: %v", err)
	}
	providers, err := s.ListProviders(ctx, UserOwner)
	if err != nil || len(providers) != 1 || providers[0].Write {
		t.Fatal(providers, err)
	}
	done := make(chan error, 1)
	go func() { _, err := s.ProviderSearch(ctx, UserOwner, metadata.ID, "x", 10); done <- err }()
	<-entered
	if err := scope.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err == nil {
		t.Fatal("stale provider call completed")
	}
	providers, err = s.ListProviders(ctx, UserOwner)
	if err != nil || len(providers) != 0 {
		t.Fatal(providers, err)
	}
	var other lifecycle.Scope
	if err := s.RegisterProvider(&other, Provider{Metadata: metadata, Search: func(context.Context, string, int) ([]dataapi.ProviderRecord, error) {
		return []dataapi.ProviderRecord{{Ref: protocol.ResourceRef{Owner: "other.provider", Type: "item", ID: "x"}, Title: "Wrong owner"}}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	defer other.Close(ctx)
	if _, err := s.ProviderSearch(ctx, UserOwner, metadata.ID, "x", 10); !errors.Is(err, ErrInvalid) {
		t.Fatalf("provider spoof: %v", err)
	}
}

func TestProviderContractAndShutdown(t *testing.T) {
	s, m := startService(t, t.TempDir())
	ctx := t.Context()
	var scope lifecycle.Scope
	defer scope.Close(ctx)
	meta := dataapi.ProviderMetadata{ID: "test.provider/item", Owner: "test.provider", ResourceType: "item", Title: "Items", Search: true, Read: true, Write: true}
	calls := 0
	p := Provider{Metadata: meta, Search: func(context.Context, string, int) ([]dataapi.ProviderRecord, error) { return nil, nil }, Get: func(_ context.Context, r protocol.ResourceRef) (dataapi.ProviderRecord, error) {
		calls++
		return dataapi.ProviderRecord{Ref: r, Title: "ok"}, nil
	}}
	if err := s.RegisterProvider(&scope, p); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	p.Metadata.Write = false
	if err := s.RegisterProvider(&scope, p); err != nil {
		t.Fatal(err)
	}
	ref := protocol.ResourceRef{Owner: meta.Owner, Type: meta.ResourceType}
	if _, err := s.ProviderGet(ctx, UserOwner, meta.ID, ref); err == nil {
		t.Fatal("empty ID accepted")
	}
	ref.ID = "valid"
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.ProviderGet(cancelled, UserOwner, meta.ID, ref); !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatal(err, calls)
	}
	if err := m.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if len(s.providers.entries) != 0 {
		t.Fatal("stale activation")
	}
}

func TestFederatedProviderQuery(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	var scope lifecycle.Scope
	for _, owner := range []string{"test.alpha", "test.beta"} {
		m := dataapi.ProviderMetadata{ID: owner + "/item", Owner: owner, ResourceType: "item", Title: "Items", Search: true}
		err := s.RegisterProvider(&scope, Provider{Metadata: m, Search: func(context.Context, string, int) ([]dataapi.ProviderRecord, error) {
			return []dataapi.ProviderRecord{{Ref: protocol.ResourceRef{Owner: owner, Type: "item", ID: "one"}, Title: owner}}, nil
		}})
		if err != nil {
			t.Fatal(err)
		}
	}
	q := dataapi.ProviderQuery{IDs: []string{"test.beta/item", "test.alpha/item", "test.missing/item"}, Query: "one", Limit: 2, SortByTitle: true}
	if _, err := s.SearchProviders(ctx, "test.alpha", q); !errors.Is(err, ErrPermission) {
		t.Fatal(err)
	}
	result, err := s.SearchProviders(ctx, UserOwner, q)
	if err != nil || len(result.Items) != 2 || result.Items[0].Ref.Owner != "test.alpha" || len(result.Unavailable) != 1 || result.Unavailable[0] != q.IDs[2] {
		t.Fatal(result, err)
	}
	q.Limit = 1
	result, err = s.SearchProviders(ctx, UserOwner, q)
	if err != nil || !result.Truncated || len(result.Items) != 1 {
		t.Fatal(result, err)
	}
}
