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
	"sort"
	"strings"
	"time"

	"github.com/pavlith/milo/services/data/blob"
	"github.com/pavlith/milo/services/data/native"
)

type SnapshotInfo struct {
	Version     int
	Collections int
	Scope       string
	Created     time.Time
	Databases   []string
	Bytes       int64
}

type snapshotEntry struct {
	Path        string
	Owner, MIME string
	Version     int
	Size        int64
	SHA256      string
}

type manifest struct {
	Format  int
	Scope   string
	Created time.Time
	Files   []snapshotEntry
}

const snapshotScope = "managed-data"
const maxSnapshotBytes = 32 << 30
const maxSnapshotEntries = 4096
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

// Backup pauses managed writers for SQLite copies and blob descriptor capture.
// The archive is published only after every entry and the manifest are durable.
func (s *Service) Backup(ctx context.Context, path string) (SnapshotInfo, error) {

	var info SnapshotInfo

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
	m := manifest{Format: 2, Scope: snapshotScope}
	type stagedFile struct {
		name, owner string
		model       blob.Metadata
		file        *os.File
	}
	var staged []stagedFile
	defer func() {
		for _, item := range staged {
			if item.file != nil {
				item.file.Close()
			}
		}
	}()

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
	// Keep the catalog and native writers paused through the instant the
	// immutable blob descriptors are acquired. Validate and pack after release.
	err = func() error {
		s.mu.Lock()
		defer s.mu.Unlock()
		if !s.running() {
			return ErrUnavailable
		}
		boundary, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		capture := func(name, owner string, db *sql.DB) error {
			if err := native.Copy(boundary, db, filepath.Join(stage, name+".sqlite")); err != nil {
				return err
			}
			staged = append(staged, stagedFile{name: name, owner: owner})
			return nil
		}
		if err := capture("data", catalogSchema.Owner, s.db); err != nil {
			return err
		}
		return s.registry.Snapshot(capture, func() error {
			return s.blobs.Snapshot(func(owner string, meta blob.Metadata, f *os.File) error {
				staged = append(staged, stagedFile{name: modelPrefix + meta.ID, owner: owner, model: meta, file: f})
				return boundary.Err()
			})
		})
	}()
	if err != nil {
		return info, err
	}
	m.Created = time.Now().UTC()
	if len(staged) > maxSnapshotEntries {
		return info, ErrInvalid
	}
	for _, item := range staged {
		if item.file != nil {
			if err := add(item.name, item.file, 0); err != nil {
				return info, err
			}
			entry := &m.Files[len(m.Files)-1]
			if entry.Size != item.model.Size || entry.SHA256 != item.model.SHA256 {
				return info, blob.ErrIntegrity
			}
			entry.Owner, entry.MIME = item.owner, item.model.MIME
			continue
		}
		snapshot := filepath.Join(stage, item.name+".sqlite")
		if item.name == "data" {
			if err := native.StripDeviceState(ctx, snapshot); err != nil {
				return info, err
			}
		}
		version, err := inspectDatabase(ctx, snapshot, item.name, item.owner, &info)
		if err != nil {
			return info, err
		}
		src, err := os.Open(snapshot)
		if err != nil {
			return info, err
		}
		if err := errors.Join(add(item.name+"/"+item.name+".sqlite", src, version), src.Close()); err != nil {
			return info, err
		}
		m.Files[len(m.Files)-1].Owner = item.owner
	}
	if err := m.describe(&info); err != nil {
		return info, err
	}
	dst, err := archive.CreateHeader(&zip.FileHeader{Name: "manifest.json", Method: zip.Store})
	if err != nil {
		return info, err
	}
	raw, err := json.Marshal(m)
	if err != nil || len(raw) > 1<<20 {
		return info, ErrInvalid
	}
	if _, err := dst.Write(raw); err != nil {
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

func inspectDatabase(ctx context.Context, path, name, owner string, info *SnapshotInfo) (int, error) {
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
	var valid bool
	if err := db.QueryRowContext(ctx, "SELECT count(*)=? AND min(version)=1 AND max(version)=? AND sum(namespace=? AND owner=?)=count(*) FROM native_history", version, version, name, owner).Scan(&valid); err != nil {
		return 0, err
	}
	if !valid {
		return 0, ErrInvalid
	}
	if name == "data" {
		if owner != catalogSchema.Owner || version != catalogSchema.Version() {
			return 0, ErrInvalid
		}
		var paired bool
		if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_sync_peers UNION ALL SELECT 1 FROM data_sync_conflicts UNION ALL SELECT 1 FROM data_sync_journal)").Scan(&paired); err != nil {
			return 0, err
		}
		if paired {
			return 0, ErrInvalid
		}
		info.Version = version
		err = db.QueryRowContext(ctx, "SELECT count(*) FROM data_collections").Scan(&info.Collections)
	}
	return version, err
}

// PreviewSnapshot verifies the archive format and content independently of an installation.
func PreviewSnapshot(ctx context.Context, path string) (SnapshotInfo, error) {
	return stageSnapshot(ctx, path, "", nil)
}

// RestoreSnapshot publishes a verified archive to a new data directory.
func RestoreSnapshot(ctx context.Context, path, dir string) (SnapshotInfo, error) {
	if !filepath.IsAbs(dir) {
		return SnapshotInfo{}, ErrInvalid
	}
	return stageSnapshot(ctx, path, dir, nil)
}

// PreviewSnapshot also verifies that the installed native owners can open their
// data, including any migrations required for this installation.
func (s *Service) PreviewSnapshot(ctx context.Context, path string) (SnapshotInfo, error) {
	return stageSnapshot(ctx, path, "", s.registry.PrepareSnapshot)
}

func (s *Service) RestoreSnapshot(ctx context.Context, path, dir string) (SnapshotInfo, error) {
	if !filepath.IsAbs(dir) {
		return SnapshotInfo{}, ErrInvalid
	}
	return stageSnapshot(ctx, path, dir, s.registry.PrepareSnapshot)
}

func stageSnapshot(ctx context.Context, path, target string, prepare func(context.Context, string, []string) error) (SnapshotInfo, error) {
	if err := ctx.Err(); err != nil {
		return SnapshotInfo{}, err
	}
	parent := ""
	if target != "" {
		parent = filepath.Dir(target)
		if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
			if err == nil {
				err = os.ErrExist
			}
			return SnapshotInfo{}, err
		}
	}
	stage, err := os.MkdirTemp(parent, ".milo-restore-")
	if err != nil {
		return SnapshotInfo{}, err
	}
	defer os.RemoveAll(stage)
	info, err := extractSnapshot(ctx, path, stage)
	if err != nil {
		return SnapshotInfo{}, err
	}
	if prepare != nil {
		if err := prepare(ctx, stage, info.Databases); err != nil {
			return SnapshotInfo{}, err
		}
	}
	if err := ctx.Err(); err != nil {
		return SnapshotInfo{}, err
	}
	if target != "" {
		if err := publishSnapshot(stage, target); err != nil {
			return SnapshotInfo{}, err
		}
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
	if stat.Size() > maxSnapshotBytes+(4<<20) {
		return info, ErrInvalid
	}
	source, err := os.Open(path)
	if err != nil {
		return info, err
	}
	defer source.Close()
	opened, err := source.Stat()
	if err != nil {
		return info, err
	}
	if !os.SameFile(stat, opened) || stat.Size() != opened.Size() {
		return info, ErrInvalid
	}
	archive, err := zip.NewReader(source, opened.Size())
	if err != nil {
		return info, err
	}
	if len(archive.File) > maxSnapshotEntries+1 {
		return info, ErrInvalid
	}
	files := map[string]*zip.File{}
	for _, f := range archive.File {
		if files[f.Name] != nil || !f.Mode().IsRegular() || f.Method != zip.Store || f.CompressedSize64 != f.UncompressedSize64 {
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
	raw, err := io.ReadAll(io.LimitReader(src, (1<<20)+1))
	src.Close()
	var m manifest
	if err != nil || json.Unmarshal(raw, &m) != nil || len(m.Files) != len(files)-1 || files[catalogPath] == nil {
		return info, ErrInvalid
	}
	if err := m.describe(&info); err != nil {
		return info, err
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
			version, err := inspectDatabase(ctx, target, name, entry.Owner, &info)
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
	actual, err := transferSnapshot(ctx, dst, io.LimitReader(src, expected.Size+1))
	if err := errors.Join(err, dst.Close()); err != nil {
		return err
	}
	if actual.Size != expected.Size || actual.SHA256 != expected.SHA256 {
		return ErrInvalid
	}
	return nil
}

func (m manifest) describe(info *SnapshotInfo) error {
	if m.Format != 2 || m.Scope != snapshotScope || m.Created.IsZero() {
		return ErrInvalid
	}
	info.Scope, info.Created = m.Scope, m.Created
	for _, entry := range m.Files {
		if entry.Size < 0 || entry.Size > maxSnapshotBytes-info.Bytes || entry.Owner == "" {
			return ErrInvalid
		}
		info.Bytes += entry.Size
		if entry.Version > 0 {
			info.Databases = append(info.Databases, strings.SplitN(entry.Path, "/", 2)[0])
		}
	}
	sort.Strings(info.Databases)
	return nil
}
