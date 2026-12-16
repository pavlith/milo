package knowledge

import (
	"context"

	"github.com/pavlith/milo/sdk/go/protocol"
)

type RelationPageResolver func(context.Context, protocol.ResourceRelationRequest) (protocol.ResourceRelationPage, error)

// readRelations collects a bounded complete snapshot. No page is persisted
// separately. Legacy providers retain the original one-shot limit.
func (o *Owner) readRelations(ctx context.Context, resource Resource) (protocol.ResourceRelations, error) {
	ref := resource.Ref
	if o.pages == nil {
		if o.relations == nil {
			return protocol.ResourceRelations{}, ErrUnavailable
		}
		readCtx, finish := o.operation(ctx)
		defer finish()
		snapshot, err := o.relations(readCtx, ref)
		if readCtx.Err() != nil {
			return protocol.ResourceRelations{}, readCtx.Err()
		}
		if err != nil {
			return protocol.ResourceRelations{}, err
		}
		if snapshot.Source != ref || snapshot.Edges == nil || len(snapshot.Edges) > protocol.MaxResourceEdges {
			return protocol.ResourceRelations{}, ErrInvalid
		}
		return snapshot, nil
	}
	if resource.Revision == "" {
		return protocol.ResourceRelations{}, ErrInvalid
	}
	result := protocol.ResourceRelations{Source: ref, Edges: []protocol.ResourceEdge{}}
	seen := map[protocol.ResourceEdge]bool{}
	for offset := 0; ; {
		if err := ctx.Err(); err != nil {
			return protocol.ResourceRelations{}, err
		}
		req := protocol.ResourceRelationRequest{Source: ref, Revision: resource.Revision, Offset: offset}
		readCtx, finish := o.operation(ctx)
		page, err := o.pages(readCtx, req)
		readErr := readCtx.Err()
		finish()
		if readErr != nil {
			return protocol.ResourceRelations{}, readErr
		}
		if err != nil {
			return protocol.ResourceRelations{}, err
		}
		if page.Source != ref || page.Revision != resource.Revision || page.Offset != offset ||
			page.Edges == nil || len(page.Edges) > protocol.MaxResourceEdges ||
			offset+len(page.Edges) > protocol.MaxPagedResourceEdges {
			return protocol.ResourceRelations{}, ErrInvalid
		}
		for _, edge := range page.Edges {
			if seen[edge] || !(Relation{Source: ref, Target: edge.Target, Kind: edge.Kind}).valid() {
				return protocol.ResourceRelations{}, ErrInvalid
			}
			seen[edge] = true
			result.Edges = append(result.Edges, edge)
		}
		if page.Next == 0 {
			if offset > 0 && len(page.Edges) == 0 {
				return protocol.ResourceRelations{}, ErrInvalid
			}
			return result, nil
		}
		if len(page.Edges) != protocol.MaxResourceEdges || page.Next != offset+len(page.Edges) ||
			page.Next >= protocol.MaxPagedResourceEdges {
			return protocol.ResourceRelations{}, ErrInvalid
		}
		offset = page.Next
	}
}
