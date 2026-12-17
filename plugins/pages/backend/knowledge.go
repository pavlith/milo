package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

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
	var indexExcluded bool
	switch ref.Type {
	case "document":
		err := s.QueryRowContext(ctx, "SELECT title,revision,NOT ("+standaloneDocument+") FROM documents WHERE id=? AND deleted=0", ref.ID).
			Scan(&title, &revision, &indexExcluded)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return protocol.IntegrationResult{}, err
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
		name, token, err := recordKnowledgeMetadata(ctx, s, ref.ID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return protocol.IntegrationResult{}, err
		}
		title, recordToken = name, token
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
	if revision > 0 || recordToken != "" {
		result.Status = "found"
		token := recordToken
		if token == "" {
			token = blockKnowledgeRevision(revision, blockView)
		}
		result.Resource = &protocol.ResourceProjection{
			Ref: ref, Title: title, Revision: token, IndexExcluded: indexExcluded,
		}
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}
