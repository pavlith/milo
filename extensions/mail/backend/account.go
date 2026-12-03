package backend

import (
	"context"
	"crypto/rand"
	"errors"
	"net/mail"
	"net/netip"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrInvalidIMAPAccount = errors.New("invalid IMAP account settings")
	ErrIMAPAccountExists  = errors.New("IMAP account already exists")
	ErrIMAPAccountMissing = errors.New("IMAP account not found")
	hostLabel             = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
)

// IMAPConfig contains the durable, non-secret connection settings. The port
// defaults to 993. Connections use implicit TLS.
type IMAPConfig struct {
	Address  string
	Host     string
	Port     uint16
	Username string
}

// AddIMAPAccount saves an account and returns its local credential lookup key.
// Creating an account does not contact the server or write any credentials.
func (s *Store) AddIMAPAccount(ctx context.Context, config IMAPConfig) (string, error) {
	config, err := normalizeIMAPConfig(config)
	if err != nil {
		return "", err
	}
	id := rand.Text()
	if err := s.insertIMAPAccount(ctx, id, config); err != nil {
		return "", err
	}
	return id, nil
}

func normalizeIMAPConfig(config IMAPConfig) (IMAPConfig, error) {
	config.Address = strings.TrimSpace(config.Address)
	address, err := mail.ParseAddress(config.Address)
	if err != nil || len(config.Address) > 254 || address.Address != config.Address ||
		config.Username == "" || len(config.Username) > 254 || !utf8.ValidString(config.Username) ||
		strings.ContainsFunc(config.Username, unicode.IsControl) {
		return config, ErrInvalidIMAPAccount
	}
	config.Host = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(config.Host), "."))
	if ip, err := netip.ParseAddr(config.Host); err == nil && ip.Zone() == "" {
		config.Host = ip.String()
	} else {
		if len(config.Host) > 253 {
			return config, ErrInvalidIMAPAccount
		}
		for label := range strings.SplitSeq(config.Host, ".") {
			if !hostLabel.MatchString(label) {
				return config, ErrInvalidIMAPAccount
			}
		}
	}
	if config.Port == 0 {
		config.Port = 993
	}
	return config, nil
}

func (s *Store) insertIMAPAccount(ctx context.Context, id string, config IMAPConfig) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO accounts (id, address) VALUES (?, ?)`, id, config.Address); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO imap_accounts (account_id, host, port, username) VALUES (?, ?, ?, ?)
		ON CONFLICT(host, port, username) DO NOTHING`, id, config.Host, config.Port, config.Username)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrIMAPAccountExists
	}
	return tx.Commit()
}

type imapAccountEntry struct {
	ID      string `json:"id"`
	Address string `json:"address"`
	Host    string `json:"host"`
	Port    uint16 `json:"port"`
}

func (s *Store) listIMAPAccounts(ctx context.Context, after string) ([]imapAccountEntry, string, error) {
	const limit = 30
	rows, err := s.db.QueryContext(ctx, `SELECT a.id, a.address, i.host, i.port FROM imap_accounts i
		JOIN accounts a ON a.id=i.account_id WHERE i.account_id > ? ORDER BY i.account_id LIMIT ?`, after, limit+1)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	entries := make([]imapAccountEntry, 0, limit)
	for rows.Next() {
		if len(entries) == limit {
			return entries, entries[limit-1].ID, nil
		}
		var entry imapAccountEntry
		if err := rows.Scan(&entry.ID, &entry.Address, &entry.Host, &entry.Port); err != nil {
			return nil, "", err
		}
		entries = append(entries, entry)
	}
	return entries, "", rows.Err()
}

func (s *Store) checkIMAPAccount(ctx context.Context, id string) error {
	var found bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM imap_accounts WHERE account_id=?)`, id).Scan(&found); err != nil {
		return err
	}
	if !found {
		return ErrIMAPAccountMissing
	}
	return nil
}
