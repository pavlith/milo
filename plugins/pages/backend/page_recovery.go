package backend

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode"

	"github.com/pavlith/milo/sdk/go/local"
)

const maxRecoveryPages = 32

func validRecoveryHeader(ref Ref, title string) bool {
	return validRecoveryID(ref.ID) && ref.Revision >= 0 && local.TextOK(title, 880) && !strings.ContainsFunc(title, unicode.IsControl)
}

type RecoveryRef struct {
	ID    string `json:"id"`
	Token string `json:"token"`
}
type RecoveryHeader struct {
	RecoveryRef
	Revision int    `json:"revision"`
	Title    string `json:"title"`
	Size     int    `json:"size"`
}
type RecoveryReadRequest struct {
	RecoveryRef
	Offset int `json:"offset"`
}
type RecoveryChunk struct {
	RecoveryRef
	Offset int    `json:"offset"`
	Size   int    `json:"size"`
	Data   string `json:"data"`
}

func (s *Store) saveRecovery(ctx context.Context, header BeginWrite, body json.RawMessage) error {
	if !validRecoveryHeader(header.Ref, header.Title) {
		return local.Invalid()
	}
	if err := ValidateContent(body); err != nil {
		return err
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if local.ValidID(header.ID) {
			var deleted bool
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM documents WHERE id=? AND deleted=1)", header.ID).Scan(&deleted); err != nil {
				return err
			}
			if deleted {
				return local.Unavailable()
			}
		}
		if header.Previous != "" {
			return local.Changed(tx.ExecContext(ctx, `UPDATE page_recovery SET token=?,base_revision=?,title=?,content=?,updated=?
 WHERE id=? AND token=?`, header.Transfer, header.Revision, header.Title, string(body), time.Now().UnixMilli(), header.ID, header.Previous))
		}
		// Never evict another unsaved document or overwrite another draft.
		return local.Changed(tx.ExecContext(ctx, `INSERT INTO page_recovery(id,token,base_revision,title,content,updated)
 SELECT ?,?,?,?,?,? WHERE (SELECT count(*) FROM page_recovery)<? ON CONFLICT(id) DO NOTHING`, header.ID, header.Transfer, header.Revision, header.Title, string(body), time.Now().UnixMilli(), maxRecoveryPages))
	})
}
func (s *Store) RecoveryHeader(ctx context.Context, req documentID) (*RecoveryHeader, error) {
	if !validRecoveryID(req.ID) {
		return nil, local.Invalid()
	}
	var h RecoveryHeader
	err := s.QueryRowContext(ctx, "SELECT id,token,base_revision,title,length(CAST(content AS BLOB)) FROM page_recovery WHERE id=?", req.ID).Scan(&h.ID, &h.Token, &h.Revision, &h.Title, &h.Size)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if h.Size < 1 || h.Size > MaxContentBytes {
		return nil, local.Invalid()
	}
	return &h, nil
}
func (s *Store) ReadRecovery(ctx context.Context, req RecoveryReadRequest) (RecoveryChunk, error) {
	if !validRecoveryID(req.ID) || !local.ValidID(req.Token) || req.Offset < 0 || req.Offset >= MaxContentBytes {
		return RecoveryChunk{}, local.Invalid()
	}
	result := RecoveryChunk{RecoveryRef: req.RecoveryRef, Offset: req.Offset}
	var chunk []byte
	err := s.QueryRowContext(ctx, `SELECT length(CAST(content AS BLOB)),substr(CAST(content AS BLOB),?,?)
 FROM page_recovery WHERE id=? AND token=?`, req.Offset+1, ReadChunkBytes, req.ID, req.Token).Scan(&result.Size, &chunk)
	if err != nil {
		return RecoveryChunk{}, err
	}
	if result.Size > MaxContentBytes || req.Offset >= result.Size || len(chunk) != min(ReadChunkBytes, result.Size-req.Offset) {
		return RecoveryChunk{}, local.Invalid()
	}
	result.Data = base64.StdEncoding.EncodeToString(chunk)
	return result, nil
}
func (s *Store) DiscardRecovery(ctx context.Context, req RecoveryRef) error {
	if !validRecoveryID(req.ID) || !local.ValidID(req.Token) {
		return local.Invalid()
	}
	// A delayed cleanup must never delete a newer checkpoint.
	_, err := s.ExecContext(ctx, "DELETE FROM page_recovery WHERE id=? AND token=?", req.ID, req.Token)
	return err
}

func validRecoveryID(id string) bool {
	return local.ValidID(id) || (strings.HasPrefix(id, "template:") && local.ValidID(strings.TrimPrefix(id, "template:")))
}
