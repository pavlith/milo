package graph

import (
	"context"
	"errors"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/data"
)

// registerData attaches Data to the existing resolver, indexing scheduler,
// graph and content-approval policy. It creates no competing knowledge index.
func (service *Service) registerData(scope *lifecycle.Scope, s *data.Service) error {
	owner, err := service.AttachPagedProvider(scope, data.RecordResourceOwner, func(ctx context.Context, ref protocol.ResourceRef) (Resource, error) {
		p, _, err := s.ResourceSnapshot(ctx, ref)
		if errors.Is(err, data.ErrNotFound) {
			return Resource{}, ErrNotFound
		}
		if err != nil {
			return Resource{}, ErrUnavailable
		}
		return Resource(p), nil
	}, s.KnowledgeEdges)
	if err != nil {
		return err
	}
	if err := owner.AttachSearchContent(s.SearchContent); err != nil {
		return err
	}
	if err := owner.AttachContent(s.ResourceContent); err != nil {
		return err
	}
	return owner.AttachIndexChanges(s.IndexChanges)
}
