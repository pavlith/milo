package agent

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/data/native"
)

const AccountsID = "agent-accounts"

type Accounts struct {
	directory string
	client    *http.Client
	repo      *native.Repository
}

type accountRegistry interface {
	Register(native.Schema) (*native.Repository, error)
}

func NewAccounts(registry accountRegistry, config string) (*Accounts, error) {
	if !filepath.IsAbs(config) {
		return nil, errConfig
	}
	repo, err := registry.Register(native.Schema{Owner: "agent", Namespace: "accounts", Tables: []string{"profile", "accounts"}, Baseline: `
 CREATE TABLE profile(id INTEGER PRIMARY KEY CHECK(id=1),host_id TEXT NOT NULL);
 CREATE TABLE accounts(position INTEGER PRIMARY KEY,client_id TEXT NOT NULL UNIQUE,subject TEXT NOT NULL,email TEXT NOT NULL,expiry TEXT NOT NULL,credential TEXT NOT NULL);
 `})
	if err != nil {
		return nil, err
	}
	return &Accounts{directory: filepath.Join(config, "ai-chatgpt"), repo: repo}, nil
}

func (s *Accounts) Definition() lifecycle.Definition {
	return lifecycle.Definition{ID: AccountsID, Dependencies: []string{"data"}, Start: func(ctx context.Context, _ *lifecycle.Scope) error {
		unlock, err := s.lock(ctx)
		if err != nil {
			return err
		}
		defer unlock()
		_, err = s.load(ctx)
		return err
	}, Stop: func(context.Context) error { return nil }}
}

func (s *Accounts) path() string { return filepath.Join(s.directory, "accounts.json") }

func readSecret(path string, dest any) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 2<<20 {
		return errAuth
	}
	raw, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(raw, dest) != nil {
		return errAuth
	}
	return nil
}

func (s *Accounts) load(ctx context.Context) (accountFile, error) {
	var f accountFile
	err := s.repo.QueryRowContext(ctx, "SELECT host_id FROM profile WHERE id=1").Scan(&f.HostID)
	if errors.Is(err, sql.ErrNoRows) {
		err = readSecret(s.path(), &f)
		if errors.Is(err, os.ErrNotExist) {
			f.HostID = "urn:uuid:" + uuid.NewString()
		} else if err != nil {
			return f, errAuth
		}
		if !strings.HasPrefix(f.HostID, "urn:uuid:") || len(f.Accounts) > 32 {
			return f, errAuth
		}
		if _, err = uuid.Parse(strings.TrimPrefix(f.HostID, "urn:uuid:")); err != nil {
			return f, errAuth
		}
		// Keep the original private file as the pre-import backup. The profile
		// row is the durable import marker, including after the last sign-out.
		if err = s.save(ctx, f); err != nil {
			return f, err
		}
		return s.load(ctx)
	}
	if err != nil {
		return f, err
	}
	rows, err := s.repo.QueryContext(ctx, "SELECT client_id,subject,email,expiry,credential FROM accounts ORDER BY position")
	if err != nil {
		return f, err
	}
	defer rows.Close()
	for rows.Next() {
		var a account
		var expiry, key string
		if err := rows.Scan(&a.ClientID, &a.Subject, &a.Email, &expiry, &key); err != nil {
			return f, err
		}
		a.Expiry, err = time.Parse(time.RFC3339Nano, expiry)
		if err != nil {
			return f, errAuth
		}
		if key != "" {
			if id, err := uuid.Parse(key); err != nil || id.String() != key {
				return f, errAuth
			}
			err = readSecret(filepath.Join(s.directory, key+".secret"), &a.Tokens)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return f, errAuth
			}
		}
		f.Accounts = append(f.Accounts, a)
	}
	return f, rows.Err()
}

// Under the credential lock, publish immutable token files first. Only the
// committed SQL rows select a generation. A failed commit leaves the old
// credentials usable and any unreferenced files eligible for cleanup.
func (s *Accounts) save(ctx context.Context, f accountFile) error {
	if len(f.Accounts) > 32 {
		return errAuth
	}
	keys := make([]string, len(f.Accounts))
	live := map[string]bool{}
	for i, a := range f.Accounts {
		if a.Tokens == (tokens{}) {
			continue
		}
		raw, err := json.Marshal(a.Tokens)
		if err != nil || len(raw) > 2<<20 {
			return errAuth
		}
		keys[i] = uuid.NewString()
		name := keys[i] + ".secret"
		file, err := os.OpenFile(filepath.Join(s.directory, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return errAuth
		}
		_, err = file.Write(raw)
		if err == nil {
			err = file.Sync()
		}
		if errors.Join(err, file.Close()) != nil {
			return errAuth
		}
		var persisted tokens
		if err := readSecret(filepath.Join(s.directory, name), &persisted); err != nil || persisted != a.Tokens {
			return errAuth
		}
		live[name] = true
	}
	dir, err := os.Open(s.directory)
	if err != nil {
		return errAuth
	}
	if errors.Join(dir.Sync(), dir.Close()) != nil {
		return errAuth
	}
	changes := make([]native.Change, 0, len(f.Accounts))
	for _, a := range f.Accounts {
		changes = append(changes, native.Change{Resource: protocol.ResourceRef{Owner: "agent", Type: "account", ID: a.ClientID}, Operation: "upsert"})
	}
	err = s.repo.Mutate(ctx, changes, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "INSERT INTO profile VALUES(1,?) ON CONFLICT(id) DO UPDATE SET host_id=excluded.host_id", f.HostID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM accounts"); err != nil {
			return err
		}
		for i, a := range f.Accounts {
			if _, err := tx.ExecContext(ctx, "INSERT INTO accounts VALUES(?,?,?,?,?,?)", i, a.ClientID, a.Subject, a.Email, a.Expiry.Format(time.RFC3339Nano), keys[i]); err != nil {
				return err
			}
		}
		var count int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM accounts").Scan(&count); err != nil || count != len(f.Accounts) {
			return errAuth
		}
		for i, a := range f.Accounts {
			var matches bool
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM accounts WHERE position=? AND client_id=? AND subject=? AND email=? AND expiry=? AND credential=?)", i, a.ClientID, a.Subject, a.Email, a.Expiry.Format(time.RFC3339Nano), keys[i]).Scan(&matches); err != nil || !matches {
				return errAuth
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	entries, _ := os.ReadDir(s.directory)
	for _, entry := range entries {
		name := entry.Name()
		if !live[name] && strings.HasSuffix(name, ".secret") {
			if id, err := uuid.Parse(strings.TrimSuffix(name, ".secret")); err == nil && id.String()+".secret" == name {
				_ = os.Remove(filepath.Join(s.directory, name))
			}
		}
	}
	return nil
}
