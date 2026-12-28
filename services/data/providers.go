package data

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/pavlith/milo/core/lifecycle"
	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Provider is a lease owned by a trusted module/plugin activation. Optional
// operations are advertised explicitly; there is no SQL or domain DB handle.
type Provider struct {
	Metadata dataapi.ProviderMetadata
	Search   func(context.Context, string, int) ([]dataapi.ProviderRecord, error)
	Get      func(context.Context, protocol.ResourceRef) (dataapi.ProviderRecord, error)
}
type providerLease struct {
	provider Provider
	ctx      context.Context
	cancel   context.CancelFunc
}
type providerRegistry struct {
	mu      sync.RWMutex
	entries map[string]*providerLease
}

func (s *Service) RegisterProvider(scope *lifecycle.Scope, provider Provider) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ready := s.running()
	if !ready {
		return ErrUnavailable
	}
	m := provider.Metadata
	if scope == nil || m.ID != m.Owner+"/"+m.ResourceType || !(protocol.ResourceRef{Owner: m.Owner, Type: m.ResourceType, ID: "x"}).Valid() || !local.TextOK(m.Title, 240) || !local.TextOK(m.TitleRU, 240) || provider.Search == nil || !m.Search || m.Write || m.Read != (provider.Get != nil) {
		return ErrInvalid
	}
	ctx, cancel := context.WithCancel(context.Background())
	lease := &providerLease{provider: provider, ctx: ctx, cancel: cancel}
	s.providers.mu.Lock()
	defer s.providers.mu.Unlock()
	if s.providers.entries == nil {
		s.providers.entries = make(map[string]*providerLease)
	}
	if s.providers.entries[m.ID] != nil {
		cancel()
		return ErrConflict
	}
	if err := scope.Add(func(context.Context) error {
		s.providers.mu.Lock()
		defer s.providers.mu.Unlock()
		cancel()
		if s.providers.entries[m.ID] == lease {
			delete(s.providers.entries, m.ID)
		}
		return nil
	}); err != nil {
		cancel()
		return err
	}
	s.providers.entries[m.ID] = lease
	return nil
}

// Provider access is native-user only until explicit cross-plugin grants are
// defined. An ordinary plugin cannot discover a provider, its size or errors.
func (s *Service) ListProviders(ctx context.Context, owner string) ([]dataapi.ProviderMetadata, error) {
	if owner != UserOwner {
		return nil, ErrPermission
	}
	s.mu.RLock()
	ready := s.running()
	s.mu.RUnlock()
	if !ready {
		return nil, ErrUnavailable
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.providers.mu.RLock()
	defer s.providers.mu.RUnlock()
	out := make([]dataapi.ProviderMetadata, 0, len(s.providers.entries))
	for _, lease := range s.providers.entries {
		if lease.ctx.Err() == nil {
			out = append(out, lease.provider.Metadata)
		}
	}
	// The catalog is stable regardless of activation map iteration order.
	sortProviders(out)
	return out, nil
}

func (s *Service) ProviderSearch(ctx context.Context, owner, id, query string, limit int) ([]dataapi.ProviderRecord, error) {
	if owner != UserOwner {
		return nil, ErrPermission
	}
	s.mu.RLock()
	ready := s.running()
	s.mu.RUnlock()
	if !ready {
		return nil, ErrUnavailable
	}
	if !local.TextOK(query, 192) || strings.TrimSpace(query) == "" || limit < 1 || limit > 24 {
		return nil, ErrInvalid
	}
	s.providers.mu.RLock()
	lease := s.providers.entries[id]
	s.providers.mu.RUnlock()
	if lease == nil {
		return nil, ErrNotFound
	}
	call, cancel := context.WithTimeout(ctx, providerTimeout)
	defer cancel()
	stop := context.AfterFunc(lease.ctx, cancel)
	defer stop()
	if err := call.Err(); err != nil {
		return nil, err
	}
	result, err := lease.provider.Search(call, query, limit)
	if cause := call.Err(); cause != nil {
		return nil, cause
	}
	if err != nil {
		return nil, ErrUnavailable
	}
	s.providers.mu.RLock()
	defer s.providers.mu.RUnlock()
	if s.providers.entries[id] != lease {
		return nil, ErrNotFound
	}
	if len(result) > limit {
		return nil, ErrInvalid
	}
	seen := map[protocol.ResourceRef]bool{}
	for _, record := range result {
		if !record.Ref.Valid() || record.Ref.Owner != lease.provider.Metadata.Owner || record.Ref.Type != lease.provider.Metadata.ResourceType || !local.TextOK(record.Title, 512) || !local.TextOK(record.Revision, 512) || seen[record.Ref] {
			return nil, ErrInvalid
		}
		seen[record.Ref] = true
	}
	if result == nil {
		result = []dataapi.ProviderRecord{}
	}
	return result, nil
}

func (s *Service) ProviderGet(ctx context.Context, owner, id string, ref protocol.ResourceRef) (dataapi.ProviderRecord, error) {
	if owner != UserOwner {
		return dataapi.ProviderRecord{}, ErrPermission
	}
	s.mu.RLock()
	ready := s.running()
	s.mu.RUnlock()
	if !ready {
		return dataapi.ProviderRecord{}, ErrUnavailable
	}
	s.providers.mu.RLock()
	lease := s.providers.entries[id]
	s.providers.mu.RUnlock()
	if !ref.Valid() || lease == nil || lease.provider.Get == nil || ref.Owner != lease.provider.Metadata.Owner || ref.Type != lease.provider.Metadata.ResourceType {
		return dataapi.ProviderRecord{}, ErrNotFound
	}
	call, cancel := context.WithTimeout(ctx, providerTimeout)
	defer cancel()
	stop := context.AfterFunc(lease.ctx, cancel)
	defer stop()
	if err := call.Err(); err != nil {
		return dataapi.ProviderRecord{}, err
	}
	result, err := lease.provider.Get(call, ref)
	if cause := call.Err(); cause != nil {
		return dataapi.ProviderRecord{}, cause
	}
	if err != nil {
		return dataapi.ProviderRecord{}, ErrNotFound
	}
	s.providers.mu.RLock()
	defer s.providers.mu.RUnlock()
	if s.providers.entries[id] != lease || result.Ref != ref || !local.TextOK(result.Revision, 512) || !local.TextOK(result.Title, 512) {
		return dataapi.ProviderRecord{}, ErrNotFound
	}
	return result, nil
}

const providerTimeout = 3 * time.Second

func sortProviders(items []dataapi.ProviderMetadata) {
	slices.SortFunc(items, func(a, b dataapi.ProviderMetadata) int { return strings.Compare(a.ID, b.ID) })
}

// SearchProviders executes a bounded metadata query over explicitly selected leases.
// The canonical ref identifies the source. Provider ranking is preserved within
// each source unless the caller requests a title sort.
func (s *Service) SearchProviders(ctx context.Context, owner string, q dataapi.ProviderQuery) (dataapi.ProviderResults, error) {
	var out dataapi.ProviderResults
	if owner != UserOwner {
		return out, ErrPermission
	}
	if len(q.IDs) < 1 || len(q.IDs) > 8 || q.Limit < 1 || q.Limit > 24 || !local.TextOK(q.Query, 192) || strings.TrimSpace(q.Query) == "" {
		return out, ErrInvalid
	}
	seen := map[string]bool{}
	for _, id := range q.IDs {
		if seen[id] || !local.TextOK(id, 155) || id == "" {
			return out, ErrInvalid
		}
		seen[id] = true
	}
	ctx, cancel := context.WithTimeout(ctx, providerTimeout)
	defer cancel()
	type result struct {
		items []dataapi.ProviderRecord
		err   error
	}
	results := make([]chan result, len(q.IDs))
	for i, id := range q.IDs {
		results[i] = make(chan result, 1)
		go func(ch chan result) {
			items, err := s.ProviderSearch(ctx, owner, id, q.Query, q.Limit)
			ch <- result{items, err}
		}(results[i])
	}
	out.Items = []dataapi.ProviderRecord{}
	for i, ch := range results {
		select {
		case <-ctx.Done():
			return dataapi.ProviderResults{}, ctx.Err()
		case r := <-ch:
			if r.err != nil {
				out.Unavailable = append(out.Unavailable, q.IDs[i])
				continue
			}
			out.Items = append(out.Items, r.items...)
		}
	}
	if err := ctx.Err(); err != nil {
		return dataapi.ProviderResults{}, err
	}
	if q.SortByTitle {
		slices.SortFunc(out.Items, func(a, b dataapi.ProviderRecord) int {
			if c := strings.Compare(a.Title, b.Title); c != 0 {
				return c
			}
			return strings.Compare(a.Ref.URI(), b.Ref.URI())
		})
	}
	out.Truncated = len(out.Items) > q.Limit
	if out.Truncated {
		out.Items = out.Items[:q.Limit]
	}
	return out, nil
}
