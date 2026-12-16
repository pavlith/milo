package backend

import (
	"context"
	"database/sql"
	"errors"

	"github.com/pavlith/milo/sdk/go/local"
)

// ViewMetadata exports identity and title only, not filters or record values.
type ViewMetadata struct {
	ID           string
	CollectionID string
	Title        string
	Revision     int
}

func (s *Store) ViewMetadata(ctx context.Context, id string) (*ViewMetadata, error) {
	if !local.ValidID(id) {
		return nil, local.Invalid()
	}
	var item ViewMetadata
	err := s.QueryRowContext(ctx, `SELECT v.id,v.collection_id,v.title,v.revision
 FROM collection_views v JOIN collections c ON c.id=v.collection_id
 WHERE v.id=? AND v.deleted=0 AND c.deleted=0`, id).
		Scan(&item.ID, &item.CollectionID, &item.Title, &item.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}
