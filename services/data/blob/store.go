// Package blob owns private streamed files outside SQLite.
package blob

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/google/uuid"
)

var ErrIntegrity = errors.New("blob integrity check failed")
var ErrInvalid = errors.New("invalid blob")

type Metadata struct {
	ID, MIME, SHA256 string
	Size             int64
}

// Files is the service capability. Only the Data lifecycle opens, closes
// and snapshots the underlying store.
type Files interface {
	Register(string, ...Metadata) error
	Ready() bool
	Stat(string) (os.FileInfo, error)
	Delete(string) error
	Put(context.Context, Metadata, io.Reader, func(*float64) error) error
	Open(context.Context, Metadata) (*os.File, error)
}

type Store struct {
	mu      sync.RWMutex
	started bool
	owner   string
	specs   map[string]Metadata
	root    *os.Root
}

// Register binds a private file namespace to the owning service and its
// immutable catalog. The catalog also describes pre-existing downloads.
func (s *Store) Register(owner string, specs ...Metadata) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started || s.owner != "" || !valid(owner) || len(specs) == 0 {
		return ErrInvalid
	}
	catalog := make(map[string]Metadata, len(specs))
	for _, m := range specs {
		if !valid(m.ID) || m.Size < 0 || m.Size == 1<<63-1 || m.MIME == "" || len(m.SHA256) != 64 || catalog[m.ID].ID != "" {
			return ErrInvalid
		}
		if _, err := hex.DecodeString(m.SHA256); err != nil {
			return ErrInvalid
		}
		catalog[m.ID] = m
	}
	s.owner, s.specs = owner, catalog
	return nil
}

func (s *Store) Start(profile string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started || !filepath.IsAbs(profile) {
		return ErrInvalid
	}
	if s.owner == "" {
		s.started = true
		return nil
	}
	// Adopt the existing model directory without copying large downloads.
	dir := profile
	for _, part := range []string{"audio", "models"} {
		dir = filepath.Join(dir, part)
		if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
		info, err := os.Lstat(dir)
		if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
			return ErrInvalid
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	s.root = root
	s.started = true
	return nil
}

func (s *Store) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.started = false
	if s.root == nil {
		return nil
	}
	err := s.root.Close()
	s.root = nil
	return err
}

func (s *Store) Ready() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.root != nil
}

func valid(id string) bool {
	return filepath.IsLocal(id) && filepath.Base(id) == id && !strings.HasPrefix(id, ".") && !strings.ContainsAny(id, "\\\x00")
}

func (s *Store) stat(id string) (os.FileInfo, error) {
	if s.root == nil || s.specs[id].ID == "" {
		return nil, ErrInvalid
	}
	info, err := s.root.Lstat(id)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, ErrInvalid
	}
	return info, nil
}

func (s *Store) Stat(id string) (os.FileInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stat(id)
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.stat(id); err != nil {
		return err
	}
	return s.root.Remove(id)
}

func (s *Store) Put(ctx context.Context, m Metadata, src io.Reader, progress func(*float64) error) error {
	// Long downloads stage outside the publication lock. Readers and
	// snapshots can continue using the last committed files.
	s.mu.RLock()
	if s.root == nil || s.specs[m.ID] != m {
		s.mu.RUnlock()
		return ErrInvalid
	}
	generation := s.root
	root, err := generation.OpenRoot(".")
	s.mu.RUnlock()
	if err != nil {
		return err
	}
	defer root.Close()
	tmp := ".download-" + uuid.NewString()
	file, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(tmp)
	defer file.Close()
	if err := transfer(ctx, m, src, file, progress); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.root != generation {
		return ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return root.Link(tmp, m.ID)
}

// Open verifies the same descriptor that is returned to the caller.
func (s *Store) Open(ctx context.Context, m Metadata) (*os.File, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.specs[m.ID] != m {
		return nil, ErrInvalid
	}
	if _, err := s.stat(m.ID); err != nil {
		return nil, err
	}
	file, err := s.root.Open(m.ID)
	if err != nil {
		return nil, err
	}
	if err = transfer(ctx, m, file, io.Discard, nil); err == nil {
		_, err = file.Seek(0, io.SeekStart)
	}
	if err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}

func transfer(ctx context.Context, m Metadata, src io.Reader, dst io.Writer, progress func(*float64) error) error {
	hash := sha256.New()
	writer := io.MultiWriter(dst, hash)
	reader := io.LimitReader(src, m.Size+1)
	buffer := make([]byte, 128<<10)
	var total, checkpoint int64
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := reader.Read(buffer)
		if _, writeErr := writer.Write(buffer[:n]); writeErr != nil {
			return writeErr
		}
		total += int64(n)
		if progress != nil && total-checkpoint >= 512<<10 && total < m.Size {
			fraction := float64(total) / float64(m.Size)
			if err := progress(&fraction); err != nil {
				return err
			}
			checkpoint = total
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	if total != m.Size || hex.EncodeToString(hash.Sum(nil)) != m.SHA256 {
		return ErrIntegrity
	}
	return ctx.Err()
}

func (s *Store) Snapshot(run func(string, Metadata, *os.File) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.owner == "" {
		return nil
	}
	if s.root == nil {
		return ErrInvalid
	}
	for id, m := range s.specs {
		if _, err := s.stat(id); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		file, err := s.root.Open(id)
		if err != nil {
			return err
		}
		// Transfer the descriptor to the caller so packaging can run after unlocking.
		if err := run(s.owner, m, file); err != nil {
			return err
		}
	}
	return nil
}
