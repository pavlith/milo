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
		if err := reserveContextProviderCall(readCtx,false); err != nil { return protocol.ResourceRelations{},err }
		snapshot, err := o.relations(readCtx, ref)
		if readCtx.Err() != nil {
			return protocol.ResourceRelations{}, readCtx.Err()
		}
		if err != nil {
			return protocol.ResourceRelations{}, err
		}
		if !snapshot.ValidFor(ref) {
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
		if err := reserveContextProviderCall(readCtx,false); err != nil { finish(); return protocol.ResourceRelations{},err }
		page, err := o.pages(readCtx, req)
		readErr := readCtx.Err()
		finish()
		if readErr != nil {
			return protocol.ResourceRelations{}, readErr
		}
		if err != nil {
			return protocol.ResourceRelations{}, err
		}
		if !page.ValidFor(req) {
			return protocol.ResourceRelations{}, ErrInvalid
		}
		for _, edge := range page.Edges {
			if seen[edge] {
				return protocol.ResourceRelations{}, ErrInvalid
			}
			seen[edge] = true
			result.Edges = append(result.Edges, edge)
		}
		if page.Next == 0 {
			return result, nil
		}
		offset = page.Next
	}
}
