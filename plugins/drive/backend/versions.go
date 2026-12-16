package backend

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"mime"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
)

type Upload struct {
	ID       string `json:"id"`
	Entry    string `json:"entry"`
	Parent   string `json:"parent"`
	Name     string `json:"name"`
	MIME     string `json:"mime"`
	Size     int    `json:"size"`
	Revision int    `json:"revision"`
}

type UploadBlock struct {
	ID     string `json:"id"`
	Offset int    `json:"offset"`
	Data   string `json:"data"`
}

func (s *Store) BeginUpload(ctx context.Context, input Upload) error {
	return s.beginUpload(ctx, input, false)
}

func (s *Store) beginUpload(ctx context.Context, input Upload, peer bool) error {
	input.Name = strings.TrimSpace(input.Name)
	if !local.ValidID(input.ID) || !local.ValidID(input.Entry) || !nameOK(input.Name) ||
		input.Size < 0 || input.Size > MaxFileBytes || input.Revision < 0 || len(input.MIME) > 160 {
		return local.Invalid()
	}
	media, _, err := mime.ParseMediaType(input.MIME)
	if err != nil {
		media = "application/octet-stream"
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM uploads WHERE started<?", time.Now().Add(-24*time.Hour).UnixMilli()); err != nil {
			return err
		}
		if peer {
			var pending int
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM uploads").Scan(&pending); err != nil { return err }
			if pending >= 64 { return local.Unavailable() }
		}
		if input.Revision > 0 {
			entry, err := entryByID(ctx, tx, input.Entry)
			if err != nil {
				return err
			}
			if entry.Kind != "file" || entry.Revision != input.Revision {
				return local.Unavailable()
			}
			input.Name, input.Parent = entry.Name, entry.Parent
		} else if err := checkParent(ctx, tx, input.Parent); err != nil {
			return err
		}
		return local.Changed(tx.ExecContext(ctx, `INSERT INTO uploads(id,entry,parent,name,mime,size,revision,started)
 VALUES(?,?,nullif(?,''),?,?,?,?,?) ON CONFLICT DO NOTHING`, input.ID, input.Entry, input.Parent,
			input.Name, media, input.Size, input.Revision, time.Now().UnixMilli()))
	})
}

func (s *Store) WriteBlock(ctx context.Context, input UploadBlock) error {
	if !local.ValidID(input.ID) || input.Offset < 0 || input.Offset%ChunkBytes != 0 ||
		len(input.Data) > base64.StdEncoding.EncodedLen(ChunkBytes) {
		return local.Invalid()
	}
	data, err := base64.StdEncoding.DecodeString(input.Data)
	if err != nil || len(data) == 0 || len(data) > ChunkBytes {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		var size, received int
		err := tx.QueryRowContext(ctx, "SELECT size,received FROM uploads WHERE id=?", input.ID).Scan(&size, &received)
		if errors.Is(err, sql.ErrNoRows) {
			return local.Unavailable()
		}
		if err != nil {
			return err
		}
		if input.Offset < received {
			var existing []byte
			if err := tx.QueryRowContext(ctx, "SELECT bytes FROM pending_chunks WHERE upload=? AND offset=?",
				input.ID, input.Offset).Scan(&existing); err != nil || !bytes.Equal(existing, data) {
				return local.Invalid()
			}
			return nil
		}
		if input.Offset != received || input.Offset+len(data) > size ||
			len(data) != min(ChunkBytes, size-received) {
			return local.Invalid()
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO pending_chunks VALUES(?,?,?)", input.ID, input.Offset, data); err != nil {
			return err
		}
		return local.Changed(tx.ExecContext(ctx, "UPDATE uploads SET received=received+? WHERE id=?", len(data), input.ID))
	})
}

type EntryID struct {
	ID string `json:"id"`
}

func (s *Store) FinishUpload(ctx context.Context, request EntryID) error {
	if !local.ValidID(request.ID) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		var input Upload
		var received int
		err := tx.QueryRowContext(ctx, "SELECT entry,coalesce(parent,''),name,mime,size,revision,received FROM uploads WHERE id=?", request.ID).
			Scan(&input.Entry, &input.Parent, &input.Name, &input.MIME, &input.Size, &input.Revision, &received)
		if errors.Is(err, sql.ErrNoRows) {
			return local.Unavailable()
		}
		if err != nil {
			return err
		}
		if received != input.Size {
			return local.Invalid()
		}
		if err := checkParent(ctx, tx, input.Parent); err != nil {
			return err
		}
		now := time.Now().UnixMilli()
		version := 1
		if input.Revision == 0 {
			if err := local.Changed(tx.ExecContext(ctx, `INSERT INTO entries(id,parent,kind,name,name_key,revision,updated,current_version)
 VALUES(?,nullif(?,''),'file',?,?,1,?,1) ON CONFLICT DO NOTHING`,
				input.Entry, input.Parent, input.Name, strings.ToLower(input.Name), now)); err != nil {
				return err
			}
		} else {
			entry, err := entryByID(ctx, tx, input.Entry)
			if err != nil {
				return err
			}
			if entry.Kind != "file" || entry.Revision != input.Revision {
				return local.Unavailable()
			}
			if err := tx.QueryRowContext(ctx, "SELECT max(version)+1 FROM versions WHERE entry=?", input.Entry).Scan(&version); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE entries SET current_version=?,revision=revision+1,updated=? WHERE id=?",
				version, now, input.Entry); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO versions VALUES(?,?,?,?,?)", input.Entry, version, input.Size, input.MIME, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO contents SELECT ?,?,offset,bytes FROM pending_chunks WHERE upload=?`,
			input.Entry, version, request.ID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM uploads WHERE id=?", request.ID)
		return err
	})
}

func (s *Store) CancelUpload(ctx context.Context, request EntryID) error {
	if !local.ValidID(request.ID) {
		return local.Invalid()
	}
	_, err := s.ExecContext(ctx, "DELETE FROM uploads WHERE id=?", request.ID)
	return err
}

type Version struct {
	Version int    `json:"version"`
	Size    int    `json:"size"`
	MIME    string `json:"mime"`
	Created int64  `json:"created"`
}

type VersionsRequest struct {
	ID     string `json:"id"`
	Before int    `json:"before"`
}

type VersionPage struct {
	Items []Version `json:"items"`
	Next  int       `json:"next"`
}

func (s *Store) Versions(ctx context.Context, input VersionsRequest) (VersionPage, error) {
	result := VersionPage{Items: []Version{}}
	if !local.ValidID(input.ID) || input.Before < 0 {
		return result, local.Invalid()
	}
	rows, err := s.QueryContext(ctx, ancestry+` SELECT version,size,mime,created FROM versions WHERE entry=? AND `+
		visibleEntry+` AND (?=0 OR version<?) ORDER BY version DESC LIMIT ?`, input.ID, input.ID, input.Before, input.Before, pageSize+1)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		if len(result.Items) == pageSize {
			result.Next = result.Items[len(result.Items)-1].Version
			break
		}
		var item Version
		if err := rows.Scan(&item.Version, &item.Size, &item.MIME, &item.Created); err != nil {
			return result, err
		}
		result.Items = append(result.Items, item)
	}
	return result, rows.Err()
}

type VersionRestore struct {
	Ref
	Version int `json:"version"`
}

func (s *Store) RestoreVersion(ctx context.Context, input VersionRestore) error {
	if !local.ValidID(input.ID) || input.Revision < 1 || input.Version < 1 {
		return local.Invalid()
	}
	return local.Changed(s.ExecContext(ctx, ancestry+` UPDATE entries SET current_version=?,revision=revision+1,updated=?
 WHERE id=? AND revision=? AND kind='file' AND `+visibleEntry+` AND EXISTS(
 SELECT 1 FROM versions WHERE entry=entries.id AND version=?)`,
		input.ID, input.Version, time.Now().UnixMilli(), input.ID, input.Revision, input.Version))
}

type FileInfo struct {
	Name string `json:"name"`
	Size int    `json:"size"`
	MIME string `json:"mime"`
}

func (s *Store) FileInfo(ctx context.Context, input ReadRequest) (FileInfo, error) {
	var file FileInfo
	if !local.ValidID(input.ID) || input.Version < 1 || input.Offset != 0 {
		return file, local.Invalid()
	}
	err := s.QueryRowContext(ctx, ancestry+` SELECT e.name,v.size,v.mime FROM entries e JOIN versions v ON e.id=v.entry
 WHERE e.id=? AND v.version=? AND `+visibleEntry, input.ID, input.ID, input.Version).Scan(&file.Name, &file.Size, &file.MIME)
	if errors.Is(err, sql.ErrNoRows) {
		err = local.Unavailable()
	}
	return file, err
}
