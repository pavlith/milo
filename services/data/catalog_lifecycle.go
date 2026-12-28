package data

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
)

type CollectionDependencies = dataapi.CollectionDependencies

func (s *Service) RenameGroup(ctx context.Context, owner, id, name string) (Group, error) {
	name, ok := normalizedName(name)
	if !ok || !validOwner(owner) || !local.ValidID(id) {
		return Group{}, ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return Group{}, ErrUnavailable
	}
	var out Group
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, "SELECT id,owner,name,created FROM data_groups WHERE owner=? AND id=?", owner, id).Scan(&out.ID, &out.Owner, &out.Name, &out.Created)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var conflict bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_groups WHERE owner=? AND name_key=? AND id<>?)", owner, strings.ToLower(name), id).Scan(&conflict); err != nil {
			return err
		}
		if conflict {
			return ErrConflict
		}
		_, err = tx.ExecContext(ctx, "UPDATE data_groups SET name=?,name_key=? WHERE owner=? AND id=?", name, strings.ToLower(name), owner, id)
		out.Name = name
		if err != nil {
			return err
		}
		return catalogChange(ctx, tx, owner, "", "group.rename", 1)
	})
	return out, err
}

// DeleteGroup rejects nonempty groups. Move their collections explicitly first.
func (s *Service) DeleteGroup(ctx context.Context, owner, id string) error {
	if !validOwner(owner) || !local.ValidID(id) {
		return ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return ErrUnavailable
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		var exists, used bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_groups WHERE owner=? AND id=?)", owner, id).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_collection_groups WHERE owner=? AND group_id=?)", owner, id).Scan(&used); err != nil {
			return err
		}
		if used {
			return ErrConflict
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM data_groups WHERE owner=? AND id=?", owner, id)
		if err != nil {
			return err
		}
		return catalogChange(ctx, tx, owner, "", "group.delete", 1)
	})
}

// UpdateCollection changes display metadata with optimistic concurrency.
func (s *Service) UpdateCollection(ctx context.Context, owner, id string, revision int64, name string, archived bool) (Collection, error) {
	name, ok := normalizedName(name)
	if !ok || revision < 1 {
		return Collection{}, ErrInvalid
	}
	var out Collection
	err := s.recordTransaction(ctx, owner, id, func(tx *sql.Tx, schema CollectionSchema, _ string) error {
		if err := s.editableSchema(ctx, tx, owner, id); err != nil {
			return err
		}
		if schema.Collection.Revision != revision {
			return ErrRevision
		}
		var conflict bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_collections WHERE owner=? AND name_key=? AND id<>?)", owner, strings.ToLower(name), id).Scan(&conflict); err != nil {
			return err
		}
		if conflict {
			return ErrConflict
		}
		now := time.Now().UnixMilli()
		if _, err := tx.ExecContext(ctx, "UPDATE data_collections SET name=?,name_key=?,archived=?,revision=revision+1,updated=max(updated,?) WHERE owner=? AND id=?", name, strings.ToLower(name), archived, now, owner, id); err != nil {
			return err
		}
		var err error
		out, err = collectionInTx(ctx, tx, owner, id)
		if err != nil {
			return err
		}
		return catalogChange(ctx, tx, owner, id, "collection.update", out.Revision)
	})
	return out, err
}

func dependenciesInTx(ctx context.Context, tx *sql.Tx, owner, cid string) (CollectionDependencies, error) {
	var out CollectionDependencies
	table, err := tableName(cid)
	if err != nil {
		return out, err
	}
	queries := []struct {
		sql  string
		args []any
		dest *int64
	}{
		{"SELECT count(*) FROM " + table, nil, &out.Records},
		{"SELECT count(*) FROM data_relations WHERE owner=? AND substr(target,1,length(?))=? AND collection_id<>?", []any{owner, "milo://milo.data/record/" + cid + ":", "milo://milo.data/record/" + cid + ":", cid}, &out.IncomingRelations},
		{"SELECT count(*) FROM data_relations WHERE owner=? AND collection_id=?", []any{owner, cid}, &out.OutgoingRelations},
		{"SELECT count(*) FROM data_computed d JOIN data_collections c ON c.id=d.collection_id WHERE c.owner=? AND c.id<>? AND json_extract(d.definition,'$.sourceCollection')=?", []any{owner, cid, cid}, &out.ComputedDependents},
		{"SELECT count(*) FROM data_views WHERE collection_id=?", []any{cid}, &out.Views},
		{"SELECT count(*) FROM data_indexes WHERE collection_id=?", []any{cid}, &out.Indexes},
	}
	for _, q := range queries {
		if err := tx.QueryRowContext(ctx, q.sql, q.args...).Scan(q.dest); err != nil {
			return out, err
		}
	}
	return out, nil
}

func (s *Service) InspectDependencies(ctx context.Context, owner, cid string) (CollectionDependencies, error) {
	var out CollectionDependencies
	err := s.recordTransaction(ctx, owner, cid, func(tx *sql.Tx, _ CollectionSchema, _ string) error {
		var err error
		out, err = dependenciesInTx(ctx, tx, owner, cid)
		return err
	})
	return out, err
}

// DeleteCollection requires an explicit confirmation for populated storage and
// rejects incoming references/computed dependents. DDL, metadata and the deletion
// receipt commit atomically. Activity is retained and identity cannot be reused.
func (s *Service) DeleteCollection(ctx context.Context, owner, cid string, revision int64, confirm bool) error {
	if revision < 1 {
		return ErrInvalid
	}
	return s.recordTransaction(ctx, owner, cid, func(tx *sql.Tx, schema CollectionSchema, table string) error {
		if err := s.editableSchema(ctx, tx, owner, cid); err != nil {
			return err
		}
		if schema.Collection.Revision != revision {
			return ErrRevision
		}
		deps, err := dependenciesInTx(ctx, tx, owner, cid)
		if err != nil {
			return err
		}
		if deps.IncomingRelations > 0 || deps.ComputedDependents > 0 {
			return ErrRelation
		}
		if !confirm && (deps.Records > 0 || deps.Views > 0 || deps.Indexes > 0) {
			return ErrUnsafeSchema
		}
		if err := queueCollectionResources(ctx, tx, owner, cid); err != nil {
			return err
		}
		if err := dropFullText(ctx, tx, cid); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DROP TABLE "+table); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM data_record_tables WHERE collection_id=?", cid); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO data_collection_tombstones(id,owner,deleted) VALUES(?,?,?)", cid, owner, time.Now().UnixMilli()); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM data_collections WHERE owner=? AND id=?", owner, cid); err != nil {
			return err
		}
		return catalogChange(ctx, tx, owner, cid, "collection.delete", revision)
	})
}
