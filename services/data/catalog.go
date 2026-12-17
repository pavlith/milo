package data

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
)

const MaxPageSize = 100

var ownerPattern = regexp.MustCompile(`^[a-z0-9_-]+(\.[a-z0-9_-]+)*$`)

type Collection = dataapi.Collection

type CollectionPage = dataapi.CollectionPage

func validOwner(owner string) bool {
	return len(owner) <= 90 && ownerPattern.MatchString(owner)
}

// CreateCollection registers metadata and creates an empty physical table. The caller must be a trusted host
// component; plugin session authorization will be added before exposing an SDK.
func (s *Service) CreateCollection(ctx context.Context, owner, id, name string) (Collection, error) {
	name = strings.TrimSpace(name)
	if !validOwner(owner) || !local.ValidID(id) || name == "" || !local.TextOK(name, 240) || strings.ContainsFunc(name, unicode.IsControl) {
		return Collection{}, ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return Collection{}, ErrUnavailable
	}
	now := time.Now().UnixMilli()
	err := local.Transaction(ctx, s.db, func(tx *sql.Tx) error {
		var deleted bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_collection_tombstones WHERE id=?)", id).Scan(&deleted); err != nil {
			return err
		}
		if deleted {
			return ErrConflict
		}
		result, err := tx.ExecContext(ctx, `INSERT INTO data_collections(id,owner,name,name_key,revision,created,updated)
 VALUES(?,?,?,?,1,?,?) ON CONFLICT DO NOTHING`, id, owner, name, strings.ToLower(name), now, now)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrConflict
		}
		if err := initializeTable(ctx, tx, id, nil); err != nil {
			return err
		}
		return catalogChange(ctx, tx, owner, id, "collection.create", 1)
	})
	if err != nil {
		return Collection{}, err
	}
	return Collection{ID: id, Owner: owner, Name: name, Revision: 1, Created: now, Updated: now}, nil
}

const collectionColumns = "id,owner,name,revision,created,updated,archived,COALESCE((SELECT group_id FROM data_collection_groups WHERE collection_id=data_collections.id),'')"

type scanner interface{ Scan(...any) error }

func readCollection(row scanner) (Collection, error) {
	var c Collection
	err := row.Scan(&c.ID, &c.Owner, &c.Name, &c.Revision, &c.Created, &c.Updated, &c.Archived, &c.GroupID)
	return c, err
}

// GetCollection does not distinguish an absent collection from one owned by
// another identity.
func (s *Service) GetCollection(ctx context.Context, owner, id string) (Collection, error) {
	if !validOwner(owner) || !local.ValidID(id) {
		return Collection{}, ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return Collection{}, ErrUnavailable
	}
	c, err := readCollection(s.db.QueryRowContext(ctx, "SELECT "+collectionColumns+" FROM data_collections WHERE owner=? AND id=?", owner, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Collection{}, ErrNotFound
	}
	return c, err
}

// ListCollections uses a bounded keyset page scoped to a single owner.
func (s *Service) ListCollections(ctx context.Context, owner, after string, limit int) (CollectionPage, error) {
	if !validOwner(owner) || (after != "" && !local.ValidID(after)) || limit < 1 || limit > MaxPageSize {
		return CollectionPage{}, ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return CollectionPage{}, ErrUnavailable
	}
	rows, err := s.db.QueryContext(ctx, "SELECT "+collectionColumns+" FROM data_collections WHERE owner=? AND id>? ORDER BY id LIMIT ?", owner, after, limit+1)
	if err != nil {
		return CollectionPage{}, err
	}
	defer rows.Close()
	page := CollectionPage{Items: make([]Collection, 0, limit)}
	for rows.Next() {
		c, err := readCollection(rows)
		if err != nil {
			return CollectionPage{}, err
		}
		if len(page.Items) == limit {
			page.Next = page.Items[limit-1].ID
			break
		}
		page.Items = append(page.Items, c)
	}
	if err := rows.Err(); err != nil {
		return CollectionPage{}, err
	}
	return page, nil
}
