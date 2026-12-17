package data

import (
	"context"
	"database/sql"
	"strings"
	"time"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
)

type Group = dataapi.Group

type GroupPage = dataapi.GroupPage

// CreateGroup registers an owner-scoped namespace for collections.
func (s *Service) CreateGroup(ctx context.Context, owner, id, name string) (Group, error) {
	name, ok := normalizedName(name)
	if !ok || !validOwner(owner) || !local.ValidID(id) {
		return Group{}, ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return Group{}, ErrUnavailable
	}
	now := time.Now().UnixMilli()
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, "INSERT INTO data_groups(id,owner,name,name_key,created) VALUES(?,?,?,?,?) ON CONFLICT DO NOTHING", id, owner, name, strings.ToLower(name), now)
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
		return catalogChange(ctx, tx, owner, "", "group.create", 1)
	})
	if err != nil {
		return Group{}, err
	}
	return Group{ID: id, Owner: owner, Name: name, Created: now}, nil
}

func (s *Service) ListGroups(ctx context.Context, owner, after string, limit int) (GroupPage, error) {
	if !validOwner(owner) || (after != "" && !local.ValidID(after)) || limit < 1 || limit > MaxPageSize {
		return GroupPage{}, ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return GroupPage{}, ErrUnavailable
	}
	rows, err := s.db.QueryContext(ctx, "SELECT id,owner,name,created FROM data_groups WHERE owner=? AND id>? ORDER BY id LIMIT ?", owner, after, limit+1)
	if err != nil {
		return GroupPage{}, err
	}
	defer rows.Close()
	page := GroupPage{Items: make([]Group, 0, limit)}
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Owner, &g.Name, &g.Created); err != nil {
			return GroupPage{}, err
		}
		if len(page.Items) == limit {
			page.Next = page.Items[limit-1].ID
			break
		}
		page.Items = append(page.Items, g)
	}
	if err := rows.Err(); err != nil {
		return GroupPage{}, err
	}
	return page, nil
}
