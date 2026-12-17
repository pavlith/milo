package backend

import (
	"context"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// ResolveKnowledge exports only live metadata of documents and persisted
// addressable blocks; neither the body nor block text is returned.
func (s *Store) ResolveKnowledge(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var ref protocol.ResourceRef
	if protocol.Decode(input, &ref) != nil || !ref.Valid() || ref.Owner != ID || !local.ValidID(ref.ID) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	result := protocol.ResourceLookup{Status: "missing"}
	var title string
	var revision int
	var blockView string
	var recordToken string
	switch ref.Type {
	case "document":
		item, err := s.Metadata(ctx, ref.ID)
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		if item != nil {
			title, revision = item.Title, item.Revision
		}
	case "collection":
		item, err := s.CollectionMetadata(ctx, ref.ID)
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		if item != nil {
			title, revision = item.Title, item.Revision
		}
	case "record":
		item, err := s.RecordMetadata(ctx, ref.ID)
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		if item != nil {
			title, revision = item.Title, item.CollectionRevision
			recordToken, err = recordKnowledgeToken(ctx, s, ref.ID)
			if err != nil {
				return protocol.IntegrationResult{}, err
			}
		}
	case "view":
		item, err := s.ViewMetadata(ctx, ref.ID)
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		if item != nil {
			title, revision = item.Title, item.Revision
		}
	case "block":
		item, err := s.BlockMetadata(ctx, ref.ID)
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		if item != nil {
			title, revision = item.Title, item.Revision
			blockView = item.liveViewID
		}
	default:
		return protocol.IntegrationResult{}, local.Invalid()
	}
	if revision > 0 {
		result.Status = "found"
		result.Resource = &protocol.ResourceProjection{
			Ref: ref, Title: title, Revision: blockKnowledgeRevision(revision, blockView),
		}
	}
	if result.Resource != nil && recordToken != "" {
		result.Resource.Revision = recordToken
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}
