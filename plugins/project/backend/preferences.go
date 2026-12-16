package backend

import (
	"context"
	"database/sql"
	"errors"

	"github.com/pavlith/milo/sdk/go/local"
)

type directoryPreferences struct {
	Layout string `json:"layout"`
}

type preferencesRequest struct {
	Layout *string `json:"layout"`
}

func (s *Store) Preferences(ctx context.Context, req preferencesRequest) (directoryPreferences, error) {
	out := directoryPreferences{Layout: "list"}
	if req.Layout != nil {
		if *req.Layout != "list" && *req.Layout != "board" {
			return out, local.Invalid()
		}
		_, err := s.ExecContext(ctx, `INSERT INTO directory_preferences(id,layout) VALUES(1,?) ON CONFLICT(id) DO UPDATE SET layout=excluded.layout`, *req.Layout)
		if err != nil {
			return out, err
		}
		out.Layout = *req.Layout
		return out, nil
	}
	err := s.QueryRowContext(ctx, "SELECT layout FROM directory_preferences WHERE id=1").Scan(&out.Layout)
	if errors.Is(err, sql.ErrNoRows) {
		return out, nil
	}
	return out, err
}
