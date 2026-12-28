package data

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/pavlith/milo/services/data/blob"
	"github.com/pavlith/milo/services/data/native"
)

type SnapshotInfo struct {
	Version     int
	Collections int
}

type snapshotEntry struct {
	Path        string
	Owner, MIME string
	Version     int
	Size        int64
	SHA256      string
}

type manifest struct {
	Format int
	Files  []snapshotEntry
}

const catalogPath = "data/data.sqlite"
const modelPrefix = "audio/models/"

func transferSnapshot(ctx context.Context, dst io.Writer, src io.Reader) (snapshotEntry, error) {
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(dst, hash), &contextReader{ctx, src})
	return snapshotEntry{Size: size, SHA256: hex.EncodeToString(hash.Sum(nil))}, err
}

type contextReader struct {
	ctx context.Context
	src io.Reader
}

func (r *contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.src.Read(p)
}

// Backup freezes Data writers across the SQLite snapshots and file streams.
// The archive is published only after every entry and the manifest are durable.
func (s *Service) Backup(ctx context.Context, path string) (SnapshotInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var info SnapshotInfo
	if !s.running() {
		return info, ErrUnavailable
	}
	if !filepath.IsAbs(path) {
		return info, ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return info, err
	}
	stage, err := os.MkdirTemp(filepath.Dir(path), ".milo-snapshot-")
	if err != nil {
		return info, err
	}
	defer os.RemoveAll(stage)
	tmp := filepath.Join(stage, "backup.zip")
	file, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return info, err
	}
	defer file.Close()
	archive := zip.NewWriter(file)
	m := manifest{Format: 1}
	add := func(name string, src io.Reader, version int) error {
		dst, err := archive.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			return err
		}
		entry, err := transferSnapshot(ctx, dst, src)
		if err != nil {
			return err
		}
		entry.Path, entry.Version = name, version
		m.Files = append(m.Files, entry)
		return nil
	}
	capture := func(name string, db *sql.DB) error {
		snapshot := filepath.Join(stage, name+".sqlite")
		if err := native.Copy(ctx, db, snapshot); err != nil {
			return err
		}
		version, err := inspectDatabase(ctx, snapshot, name, &info)
		if err != nil {
			return err
		}
		src, err := os.Open(snapshot)
		if err != nil {
			return err
		}
		defer src.Close()
		return add(name+"/"+name+".sqlite", src, version)
	}
	if err := capture("data", s.db); err != nil {
		return info, err
	}
	if err := s.registry.Snapshot(capture); err != nil {
		return info, err
	}
	if err := s.blobs.Snapshot(func(owner string, meta blob.Metadata, f *os.File) error {
		if err := add(modelPrefix+meta.ID, f, 0); err != nil {
			return err
		}
		entry := &m.Files[len(m.Files)-1]
		if entry.Size != meta.Size || entry.SHA256 != meta.SHA256 {
			return blob.ErrIntegrity
		}
		entry.Owner, entry.MIME = owner, meta.MIME
		return nil
	}); err != nil {
		return info, err
	}
	dst, err := archive.Create("manifest.json")
	if err != nil {
		return info, err
	}
	if err := json.NewEncoder(dst).Encode(m); err != nil {
		return info, err
	}
	if err := archive.Close(); err != nil {
		return info, err
	}
	if err := errors.Join(file.Sync(), file.Close(), ctx.Err()); err != nil {
		return info, err
	}
	return info, os.Link(tmp, path)
}

func inspectDatabase(ctx context.Context, path, name string, info *SnapshotInfo) (int, error) {
	db, err := native.OpenSnapshot(path)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	var app, version int
	if err := db.QueryRowContext(ctx, "PRAGMA application_id").Scan(&app); err != nil {
		return 0, err
	}
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return 0, err
	}
	if app != 0x4d494c4f || version < 1 {
		return 0, ErrInvalid
	}
	if err := native.Check(ctx, db); err != nil {
		return 0, err
	}
	if name == "data" {
		if version != catalogSchema.Version() {
			return 0, ErrInvalid
		}
		info.Version = version
		err = db.QueryRowContext(ctx, "SELECT count(*) FROM data_collections").Scan(&info.Collections)
	} else {
		var valid bool
		err = db.QueryRowContext(ctx, "SELECT count(*)=? AND min(version)=1 AND max(version)=? AND sum(namespace=?)=count(*) FROM native_history", version, version, name).Scan(&valid)
		if err == nil && !valid {
			return 0, ErrInvalid
		}
	}
	return version, err
}

func PreviewSnapshot(ctx context.Context, path string) (SnapshotInfo, error) {
	stage, err := os.MkdirTemp("", "milo-preview-")
	if err != nil {
		return SnapshotInfo{}, err
	}
	defer os.RemoveAll(stage)
	return extractSnapshot(ctx, path, stage)
}

// Restore only writes to a new profile directory. A failed validation
// removes the directory created by this invocation.
func RestoreSnapshot(ctx context.Context, path, dir string) (SnapshotInfo, error) {
	if !filepath.IsAbs(dir) {
		return SnapshotInfo{}, ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return SnapshotInfo{}, err
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		return SnapshotInfo{}, err
	}
	info, err := extractSnapshot(ctx, path, dir)
	if err != nil {
		return SnapshotInfo{}, errors.Join(err, os.RemoveAll(dir))
	}
	return info, nil
}

func extractSnapshot(ctx context.Context, path, dir string) (SnapshotInfo, error) {
	var info SnapshotInfo
	if !filepath.IsAbs(path) {
		return info, ErrInvalid
	}
	stat, err := os.Lstat(path)
	if err != nil {
		return info, err
	}
	if !stat.Mode().IsRegular() {
		return info, ErrInvalid
	}
	archive, err := zip.OpenReader(path)
	if err != nil {
		return info, err
	}
	defer archive.Close()
	files := map[string]*zip.File{}
	for _, f := range archive.File {
		if files[f.Name] != nil || !f.Mode().IsRegular() {
			return info, ErrInvalid
		}
		files[f.Name] = f
	}
	header := files["manifest.json"]
	if header == nil || header.UncompressedSize64 > 1<<20 {
		return info, ErrInvalid
	}
	src, err := header.Open()
	if err != nil {
		return info, err
	}
	raw, err := io.ReadAll(io.LimitReader(src, 1<<20))
	src.Close()
	var m manifest
	if err != nil || json.Unmarshal(raw, &m) != nil || m.Format != 1 || len(m.Files) != len(files)-1 || files[catalogPath] == nil {
		return info, ErrInvalid
	}
	delete(files, "manifest.json")
	for _, entry := range m.Files {
		f := files[entry.Path]
		if f == nil || entry.Size < 0 || uint64(entry.Size) != f.UncompressedSize64 || f.Method != zip.Store {
			return info, ErrInvalid
		}
		delete(files, entry.Path)
		name := strings.SplitN(entry.Path, "/", 2)[0]
		if entry.Version == 0 {
			id, ok := strings.CutPrefix(entry.Path, modelPrefix)
			if entry.Owner != "audio" || entry.MIME == "" || !ok || !filepath.IsLocal(id) || filepath.Base(id) != id || strings.HasPrefix(id, ".") || strings.Contains(id, "\\") {
				return info, ErrInvalid
			}
		} else if !native.ValidNamespace(name) || entry.Path != name+"/"+name+".sqlite" {
			return info, ErrInvalid
		}
		target := filepath.Join(dir, entry.Path)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return info, err
		}
		if err := extractFile(ctx, f, target, entry); err != nil {
			return info, err
		}
		if entry.Version != 0 {
			version, err := inspectDatabase(ctx, target, name, &info)
			if err != nil {
				return info, err
			}
			if version != entry.Version {
				return info, ErrInvalid
			}
		}
	}
	if info.Version == 0 {
		return info, ErrInvalid
	}
	return info, ctx.Err()
}

func extractFile(ctx context.Context, f *zip.File, target string, expected snapshotEntry) error {
	src, err := f.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	actual, err := transferSnapshot(ctx, dst, src)
	if err := errors.Join(err, dst.Close()); err != nil {
		return err
	}
	if actual.Size != expected.Size || actual.SHA256 != expected.SHA256 {
		return ErrInvalid
	}
	return nil
}
