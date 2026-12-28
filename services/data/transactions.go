package data

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const MaxTransactionCollections = 16

type CollectionMutation = dataapi.CollectionMutation

type CollectionMutationResult = dataapi.CollectionMutationResult

// MutateCollections commits an owner-scoped, bounded transaction across
// multiple collections. Authorization and schema revisions are checked
// inside the transaction before executing any mutations.
func (s *Service) MutateCollections(ctx context.Context, owner string, batch []CollectionMutation) ([]CollectionMutationResult, error) {
	return s.runMutations(ctx, owner, batch, false)
}

// PreviewCollections runs the same permission, constraint and relation checks
// as commit, without publishing rows, feed entries or resource changes.
func (s *Service) PreviewCollections(ctx context.Context, owner string, batch []CollectionMutation) ([]CollectionMutationResult, error) {
	return s.runMutations(ctx, owner, batch, true)
}

func (s *Service) runMutations(ctx context.Context, owner string, batch []CollectionMutation, preview bool) ([]CollectionMutationResult, error) {
	if !validOwner(owner) || len(batch) == 0 || len(batch) > MaxTransactionCollections {
		return nil, ErrInvalid
	}
	seen := map[string]bool{}
	totalOps, totalBytes := 0, 0
	for _, group := range batch {
		if !local.ValidID(group.CollectionID) || seen[group.CollectionID] || group.SchemaRevision < 1 {
			return nil, ErrInvalid
		}
		seen[group.CollectionID] = true
		if err := validateBatch(group.Operations); err != nil {
			return nil, err
		}
		totalOps += len(group.Operations)
		if totalOps > MaxBatchSize {
			return nil, ErrInvalid
		}
		for _, op := range group.Operations {
			for id, value := range op.Values {
				totalBytes += len(id) + len(value)
			}
		}
		if totalBytes > MaxBatchBytes {
			return nil, ErrRecordSize
		}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return nil, ErrUnavailable
	}
	out := make([]CollectionMutationResult, 0, len(batch))
	rollback := errors.New("successful mutation preview")
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		schemas := make([]CollectionSchema, len(batch))
		for i, group := range batch {
			schema, err := schemaInTx(ctx, tx, owner, group.CollectionID)
			if err != nil {
				return err
			}
			if schema.Collection.Revision != group.SchemaRevision {
				return ErrRevision
			}
			schemas[i] = schema
		}
		transactionID, err := changeTransactionID()
		if err != nil {
			return err
		}
		var journal syncTransaction
		if owner == UserOwner && !s.replaying {
			if err := journal.begin(ctx, tx, batch, schemas, transactionID); err != nil {
				return err
			}
		}
		size := 0
		var targets, deleted []protocol.ResourceRef
		for i, group := range batch {
			table, err := tableName(group.CollectionID)
			if err != nil {
				return err
			}
			results := make([]RecordMutationResult, 0, len(group.Operations))
			for j, op := range group.Operations {
				if journal.enabled() {
					if err := journal.capture(ctx, tx, group.CollectionID, table, schemas[i].Fields, op); err != nil {
						return err
					}
				}
				result, err := applyRecordMutation(ctx, tx, table, schemas[i].Fields, op)
				if err != nil {
					return fmt.Errorf("collection %d mutation %d: %w", i, j, err)
				}
				if result.Record != nil {
					for id, value := range result.Record.Values {
						size += len(id) + len(value)
					}
					if size > MaxBatchBytes {
						return ErrRecordSize
					}
				}
				refs, err := syncRecordRelations(ctx, tx, owner, group.CollectionID, op.ID, schemas[i].Fields, result.Record)
				if err != nil {
					return err
				}
				targets = append(targets, refs...)
				if op.Kind == RemoveRecord {
					ref, err := RecordReference(group.CollectionID, op.ID)
					if err != nil {
						return err
					}
					deleted = append(deleted, ref)
				}
				if err := mutationChange(ctx, tx, owner, transactionID, group.CollectionID, op, result); err != nil {
					return err
				}
				results = append(results, result)
			}
			out = append(out, CollectionMutationResult{CollectionID: group.CollectionID, Results: results})
		}
		if err := validateInternalTargets(ctx, tx, owner, targets); err != nil {
			return err
		}
		if err := validateDeletedTargets(ctx, tx, owner, deleted); err != nil {
			return err
		}
		if preview {
			return rollback
		}
		return journal.commit(ctx, tx)
	})
	if err == rollback {
		return out, ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}
