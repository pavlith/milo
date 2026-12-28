package graph

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

// ResourceNeighbors reads one bounded page without refreshing projections or
// mutating the relation index. Authorization is checked before each live read.
func (s *Service) ResourceNeighbors(parent context.Context, q protocol.ResourceNeighborQuery, authorize func(protocol.ResourceRef) bool) (protocol.ResourceNeighborPage, error) {
	if !q.Valid() || authorize == nil {
		return protocol.ResourceNeighborPage{}, ErrInvalid
	}
	if !authorize(q.Ref) {
		return protocol.ResourceNeighborPage{}, ErrOwner
	}
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()
	page := protocol.ResourceNeighborPage{
		Ref: q.Ref, Direction: q.Direction, Items: []protocol.ResourceNeighbor{},
		Indexed: q.Direction == "incoming", Supported: true,
	}
	if page.Indexed {
		backlinks, err := s.backlinks(ctx, q.Ref, q.After, q.Kind, authorize)
		if err != nil {
			return protocol.ResourceNeighborPage{}, err
		}
		page.Next, page.Incomplete = backlinks.Next, backlinks.Incomplete
		for _, item := range backlinks.Items {
			page.Items = append(page.Items, protocol.ResourceNeighbor{
				Relation: Relation{Source: item.Resource.Ref, Target: q.Ref, Kind: item.Kind},
				Resource: protocol.ResourceProjection(item.Resource),
			})
		}
	} else {
		seed, err := s.resolveIndexed(ctx, q.Ref)
		if err != nil {
			return protocol.ResourceNeighborPage{}, err
		}
		s.mu.Lock()
		owner := s.owners[q.Ref.Owner]
		if owner == nil || !owner.active() {
			s.mu.Unlock()
			return protocol.ResourceNeighborPage{}, ErrUnavailable
		}
		page.Supported = owner.relations != nil || owner.pages != nil
		s.mu.Unlock()
		edges, err := s.graphOutgoing(ctx, seed)
		if err != nil {
			return protocol.ResourceNeighborPage{}, err
		}
		if q.Kind != "" {
			edges = slices.DeleteFunc(edges, func(e Relation) bool { return e.Kind != q.Kind })
		}
		sort.Slice(edges, func(i, j int) bool {
			if edges[i].Target != edges[j].Target {
				return edges[i].Target.URI() < edges[j].Target.URI()
			}
			return edges[i].Kind < edges[j].Kind
		})
		// The fingerprint also works for providers without revision tokens.
		// Bind the continuation to the selected identity and actual edge set.
		raw, err := json.Marshal(struct {
			Ref      protocol.ResourceRef
			Kind     string
			Revision string
			Edges    []Relation
		}{q.Ref, q.Kind, seed.Revision, edges})
		if err != nil {
			return protocol.ResourceNeighborPage{}, err
		}
		page.Snapshot = fmt.Sprintf("%x", sha256.Sum256(raw))
		if q.After > 0 && (q.Snapshot != page.Snapshot || q.After >= int64(len(edges))) {
			return protocol.ResourceNeighborPage{}, ErrUnavailable
		}
		start := int(q.After)
		end := min(start+protocol.ResourceNeighborPageSize, len(edges))
		if end < len(edges) {
			page.Next = int64(end)
		}
		for _, edge := range edges[start:end] {
			if err := ctx.Err(); err != nil {
				return protocol.ResourceNeighborPage{}, err
			}
			if !authorize(edge.Target) {
				page.Incomplete = true
				continue
			}
			target, err := s.resolveIndexed(ctx, edge.Target)
			if errors.Is(err, ErrNotFound) {
				continue
			}
			if err != nil {
				page.Incomplete = true
				continue
			}
			page.Items = append(page.Items, protocol.ResourceNeighbor{Relation: edge, Resource: protocol.ResourceProjection(target)})
		}
		latest, err := s.resolveIndexed(ctx, q.Ref)
		if err != nil {
			return protocol.ResourceNeighborPage{}, err
		}
		if latest.Revision != seed.Revision {
			return protocol.ResourceNeighborPage{}, ErrUnavailable
		}
	}
	if err := ctx.Err(); err != nil {
		return protocol.ResourceNeighborPage{}, err
	}
	if !page.ValidFor(q) {
		return protocol.ResourceNeighborPage{}, ErrInvalid
	}
	return page, nil
}
