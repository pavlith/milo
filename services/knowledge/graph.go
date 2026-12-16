package knowledge

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const (
	MaxGraphDepth = 4
	MaxGraphNodes = 128
	MaxGraphEdges = 256
	graphCandidateBudget = 512
	graphIncomingPages = 4
	graphTimeout = 20 * time.Second
	Both Direction = "both"
)

type GraphRequest struct {
	Seed protocol.ResourceRef
	Depth int
	Direction Direction
	MaxNodes int
	MaxEdges int
}

type GraphNode struct {
	Resource Resource `json:"resource"`
	Depth int `json:"depth"`
}

// GraphResult is a bounded neighborhood, not an atomic global snapshot.
// IncomingIndexed means reverse discovery uses verified index candidates only.
type GraphResult struct {
	Seed protocol.ResourceRef `json:"seed"`
	Nodes []GraphNode `json:"nodes"`
	Edges []Relation `json:"edges"`
	Truncated bool `json:"truncated"`
	Incomplete bool `json:"incomplete"`
	IncomingIndexed bool `json:"incomingIndexed"`
}

func (r GraphRequest) valid() bool {
	return r.Seed.Valid() && r.Depth >= 0 && r.Depth <= MaxGraphDepth &&
		(r.Direction == Outgoing || r.Direction == Incoming || r.Direction == Both) &&
		r.MaxNodes >= 1 && r.MaxNodes <= MaxGraphNodes &&
		r.MaxEdges >= 1 && r.MaxEdges <= MaxGraphEdges
}

// Graph performs a read-only breadth-first traversal. Authorize every
// endpoint before reading its metadata or exposing an edge. Caller
// cancellation discards the result; the internal deadline returns a prefix.
func (s *Service) Graph(parent context.Context, req GraphRequest, authorize func(protocol.ResourceRef) bool) (GraphResult, error) {
	if !req.valid() || authorize == nil {
		return GraphResult{}, ErrInvalid
	}
	if !authorize(req.Seed) {
		return GraphResult{}, ErrOwner
	}
	ctx, cancel := context.WithTimeout(parent, graphTimeout)
	defer cancel()
	seed, err := s.Resolve(ctx, req.Seed)
	if err != nil {
		return GraphResult{}, err
	}
	result := GraphResult{
		Seed: req.Seed, Nodes: []GraphNode{{Resource: seed}},
		Edges: []Relation{}, IncomingIndexed: req.Direction != Outgoing,
	}
	nodes := map[protocol.ResourceRef]Resource{req.Seed: seed}
	edges := map[Relation]bool{}
	budget := graphCandidateBudget
	add := func(edge Relation, resource Resource, depth int) {
		if edges[edge] {
			return
		}
		known, exists := nodes[resource.Ref]
		if exists && known.Revision != resource.Revision {
			result.Incomplete = true
			return
		}
		if len(result.Edges) >= req.MaxEdges || (!exists && len(result.Nodes) >= req.MaxNodes) {
			result.Truncated = true
			return
		}
		if !exists {
			nodes[resource.Ref] = resource
			result.Nodes = append(result.Nodes, GraphNode{Resource: resource, Depth: depth})
		}
		edges[edge] = true
		result.Edges = append(result.Edges, edge)
	}
	for i := 0; i < len(result.Nodes); i++ {
		node := result.Nodes[i]
		if node.Depth >= req.Depth {
			continue
		}
		if ctx.Err() != nil || budget <= 0 {
			result.Truncated = true
			break
		}
		if !authorize(node.Resource.Ref) {
			result.Incomplete = true
			continue
		}
		if req.Direction != Incoming {
			snapshot, err := s.graphOutgoing(ctx, node.Resource)
			if err != nil {
				result.Incomplete = true
			} else {
				sort.Slice(snapshot, func(i,j int) bool {
					a,b := snapshot[i],snapshot[j]
					if a.Target != b.Target { return a.Target.URI() < b.Target.URI() }
					return a.Kind < b.Kind
				})
				for _, edge := range snapshot {
					if ctx.Err() != nil || budget <= 0 {
						result.Truncated = true
						break
					}
					budget--
					if !authorize(edge.Target) {
						result.Incomplete = true
						continue
					}
					if edges[edge] {
						continue
					}
					if _, exists := nodes[edge.Target]; len(result.Edges) >= req.MaxEdges || (!exists && len(result.Nodes) >= req.MaxNodes) {
						result.Truncated = true
						continue
					}
					target, err := s.Resolve(ctx, edge.Target)
					if errors.Is(err, ErrNotFound) {
						continue
					}
					if err != nil {
						result.Incomplete = true
						continue
					}
					add(edge, target, node.Depth+1)
				}
			}
		}
		if req.Direction != Outgoing {
			var after int64
			for pageNumber := 0; pageNumber < graphIncomingPages; pageNumber++ {
				if ctx.Err() != nil || budget < backlinkPageSize {
					result.Truncated = true
					break
				}
				budget -= backlinkPageSize
				page, err := s.Backlinks(ctx, node.Resource.Ref, after, authorize)
				if err != nil {
					result.Incomplete = true
					break
				}
				result.Incomplete = result.Incomplete || page.Incomplete
				for _, item := range page.Items {
					add(Relation{Source: item.Resource.Ref, Target: node.Resource.Ref, Kind: item.Kind}, item.Resource, node.Depth+1)
				}
				if page.Next == 0 {
					break
				}
				if page.Next <= after {
					result.Incomplete = true
					break
				}
				after = page.Next
				if pageNumber+1 == graphIncomingPages {
					result.Truncated = true
				}
			}
		}
	}
	if err := parent.Err(); err != nil {
		return GraphResult{}, err
	}
	if ctx.Err() != nil {
		result.Truncated = true
	}
	return result, nil
}

// Read a complete provider snapshot, but resolve only selected targets.
// Do not refresh or replace the relation index as a side effect.
func (s *Service) graphOutgoing(parent context.Context, resource Resource) ([]Relation, error) {
	s.mu.Lock()
	owner := s.owners[resource.Ref.Owner]
	if owner == nil || !owner.active() {
		s.mu.Unlock()
		return nil, ErrUnavailable
	}
	supported := owner.relations != nil || owner.pages != nil
	s.mu.Unlock()
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	stop := context.AfterFunc(owner.ctx, cancel)
	defer stop()
	current, err := s.Resolve(ctx, resource.Ref)
	if err != nil {
		return nil, err
	}
	if current.Revision != resource.Revision {
		return nil, ErrUnavailable
	}
	if !supported {
		return nil, nil
	}
	snapshot, err := owner.readRelations(ctx, current)
	if err != nil {
		return nil, err
	}
	edges := make([]Relation, 0, len(snapshot.Edges))
	seen := map[Relation]bool{}
	for _, item := range snapshot.Edges {
		edge := Relation{Source: resource.Ref, Target: item.Target, Kind: item.Kind}
		if !edge.valid() || seen[edge] {
			return nil, ErrInvalid
		}
		seen[edge] = true
		edges = append(edges, edge)
	}
	if owner.pages != nil {
		latest, err := s.Resolve(ctx, resource.Ref)
		if err != nil {
			return nil, err
		}
		if latest.Revision != current.Revision {
			return nil, ErrUnavailable
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !owner.active() {
		return nil, ErrUnavailable
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return edges, nil
}
