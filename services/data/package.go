package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const packageFormat = "milo.data.collections/1"
const maxPackageRecords = 10000

// Packages contain logical data only. Ownership, revision counters, change
// history, archive flags and physical storage are controlled by the destination.
type collectionBundle struct {
	Format      string               `json:"format"`
	Collections []portableCollection `json:"collections"`
}
type portableCollection struct {
	ID       string           `json:"id"`
	Name     string           `json:"name"`
	Fields   []Field          `json:"fields"`
	Views    []ViewSpec       `json:"views"`
	Computed []ComputedSpec   `json:"computed"`
	Indexes  []IndexSpec      `json:"indexes"`
	Records  []portableRecord `json:"records"`
}
type portableRecord struct {
	ID     string       `json:"id"`
	Values RecordValues `json:"values"`
}
type PackageSummary = dataapi.PackageSummary

// Reuse the canonical schema, view, index and record operations in a single
// SQLite transaction. Only the outer transaction publishes invalidations.
func (s *Service) packageTransaction(ctx context.Context, preview bool, run func(*Service, *sql.Tx) error) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return ErrUnavailable
	}
	rollback := errors.New("package preview")
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		scoped := &Service{db: s.db, ctx: s.ctx, packageTx: tx}
		if err := run(scoped, tx); err != nil {
			return err
		}
		if preview {
			return rollback
		}
		return ctx.Err()
	})
	if err == rollback {
		return ctx.Err()
	}
	return err
}

func (s *Service) ExportPackage(ctx context.Context, owner string, ids []string) (string, error) {
	if !validOwner(owner) || len(ids) == 0 || len(ids) > MaxTransactionCollections {
		return "", ErrInvalid
	}
	bundle := collectionBundle{Format: packageFormat}
	seen := map[string]bool{}
	err := s.packageTransaction(ctx, false, func(store *Service, tx *sql.Tx) error {
		size, count := 0, 0
		for _, id := range ids {
			if !local.ValidID(id) || seen[id] {
				return ErrInvalid
			}
			seen[id] = true
			schema, err := schemaInTx(ctx, tx, owner, id)
			if err != nil {
				return err
			}
			item := portableCollection{ID: id, Name: schema.Collection.Name, Fields: schema.Fields, Records: []portableRecord{}, Views: []ViewSpec{}}
			if item.Indexes, err = indexesInTx(ctx, tx, id); err != nil {
				return err
			}
			if item.Computed, err = computedSpecs(ctx, tx, id); err != nil {
				return err
			}
			views, err := viewsInTx(ctx, tx, schema)
			if err != nil {
				return err
			}
			for _, view := range views.Views {
				item.Views = append(item.Views, view.Definition)
			}
			metadata, err := json.Marshal(item)
			if err != nil {
				return err
			}
			size += len(metadata)
			if size > MaxBatchBytes {
				return ErrRecordSize
			}
			for after := ""; ; {
				page, err := store.ListRecords(ctx, owner, id, after, MaxPageSize)
				if err != nil {
					return err
				}
				for _, r := range page.Items {
					count++
					for key, value := range r.Values {
						size += len(key) + len(value)
					}
					if size > MaxBatchBytes || count > maxPackageRecords {
						return ErrRecordSize
					}
					item.Records = append(item.Records, portableRecord{ID: r.ID, Values: r.Values})
				}
				if page.Next == "" {
					break
				}
				after = page.Next
			}
			bundle.Collections = append(bundle.Collections, item)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(bundle)
	if err != nil {
		return "", err
	}
	if len(raw) > MaxBatchBytes {
		return "", ErrRecordSize
	}
	return string(raw), ctx.Err()
}

func (s *Service) ImportPackage(ctx context.Context, owner, payload string, preview bool) (PackageSummary, error) {
	var bundle collectionBundle
	if !validOwner(owner) || len(payload) > MaxBatchBytes || protocol.Decode([]byte(payload), &bundle) != nil || bundle.Format != packageFormat || len(bundle.Collections) == 0 || len(bundle.Collections) > MaxTransactionCollections {
		return PackageSummary{}, ErrInvalid
	}
	var summary PackageSummary
	err := s.packageTransaction(ctx, preview, func(store *Service, tx *sql.Tx) error {
		for _, c := range bundle.Collections {
			summary.Records += len(c.Records)
			if summary.Records > maxPackageRecords {
				return ErrRecordSize
			}
			if _, err := store.CreateCollection(ctx, owner, c.ID, c.Name); err != nil {
				return err
			}
			if _, err := store.ReplaceSchema(ctx, owner, c.ID, 1, "", c.Fields); err != nil {
				return err
			}
			summary.Collections = append(summary.Collections, strings.TrimSpace(c.Name))
			summary.Fields += len(c.Fields)
		}
		tid, err := changeTransactionID()
		if err != nil {
			return err
		}
		var refs []protocol.ResourceRef
		for _, c := range bundle.Collections {
			schema, err := schemaInTx(ctx, tx, owner, c.ID)
			if err != nil {
				return err
			}
			table, err := tableName(c.ID)
			if err != nil {
				return err
			}
			for _, row := range c.Records {
				if err := ctx.Err(); err != nil {
					return err
				}
				op := RecordMutation{Kind: InsertRecord, ID: row.ID, Values: row.Values}
				if err := validateBatch([]RecordMutation{op}); err != nil {
					return err
				}
				result, err := applyRecordMutation(ctx, tx, table, schema.Fields, op)
				if err != nil {
					return err
				}
				targets, err := syncRecordRelations(ctx, tx, owner, c.ID, row.ID, schema.Fields, result.Record)
				if err != nil {
					return err
				}
				refs = append(refs, targets...)
				if err := mutationChange(ctx, tx, owner, tid, c.ID, op, result); err != nil {
					return err
				}
			}
			revision := schema.Collection.Revision
			if len(c.Indexes) > 0 {
				if _, err := store.ReplaceIndexes(ctx, owner, c.ID, revision, c.Indexes); err != nil {
					return err
				}
				revision++
			}
			if len(c.Computed) > 0 {
				if _, err := store.ReplaceComputed(ctx, owner, c.ID, revision, c.Computed); err != nil {
					return err
				}
				revision++
			}
			if len(c.Views) > 0 {
				if _, err := store.ReplaceViews(ctx, owner, c.ID, revision, c.Views); err != nil {
					return err
				}
			}
		}
		return validateInternalTargets(ctx, tx, owner, refs)
	})
	if err != nil {
		return PackageSummary{}, err
	}
	return summary, nil
}
