package backend

import (
	"context"
	"crypto/rand"
	"database/sql"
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
	OAuth2 bool // explicit transport selection; never inferred from a password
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
	ID       string `json:"id"`
	Address  string `json:"address"`
	Host     string `json:"host,omitempty"`
	Port     uint16 `json:"port,omitempty"`
	Username string `json:"username,omitempty"`
	LastSync int64  `json:"lastSync,omitempty"`
	Provider string `json:"provider,omitempty"`
	ReconnectRequired bool `json:"reconnectRequired,omitempty"`
}

func (s *Store) listAccounts(ctx context.Context, after string, onlyIMAP bool) ([]imapAccountEntry, string, error) {
	const limit = 20
	rows, err := s.db.QueryContext(ctx, `SELECT a.id, a.address, COALESCE(i.host, ''), COALESCE(i.port, 0),
		COALESCE(i.username, ''), COALESCE(i.last_sync, 0),COALESCE(o.provider,''),COALESCE(o.refresh_pending,0) FROM accounts a
		LEFT JOIN imap_accounts i ON a.id=i.account_id
		LEFT JOIN mail_oauth_accounts o ON o.account_id=a.id
		WHERE a.id > ? AND (NOT ? OR i.account_id IS NOT NULL) ORDER BY a.id LIMIT ?`, after, onlyIMAP, limit+1)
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
		if err := rows.Scan(&entry.ID, &entry.Address, &entry.Host, &entry.Port, &entry.Username, &entry.LastSync, &entry.Provider,&entry.ReconnectRequired); err != nil {
			return nil, "", err
		}
		entries = append(entries, entry)
	}
	return entries, "", rows.Err()
}

func (s *Store) updateAccount(ctx context.Context, id string, config IMAPConfig) error {
	if _, busy := s.inboxSyncs.LoadOrStore(id, struct{}{}); busy {
		return ErrIMAPSyncRunning
	}
	defer s.inboxSyncs.Delete(id)
	if err:=s.requirePasswordAccount(ctx,id);err!=nil{return err}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var conflict bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM imap_accounts
		WHERE account_id <> ? AND host = ? AND port = ? AND username = ?)`, id, config.Host, config.Port, config.Username).Scan(&conflict)
	if err != nil {
		return err
	}
	if conflict {
		return ErrIMAPAccountExists
	}
	result, err := tx.ExecContext(ctx, `UPDATE imap_accounts SET
		reset_inbox = reset_inbox OR host <> ? OR port <> ? OR username <> ?,
		last_sync = CASE WHEN host = ? AND port = ? AND username = ? THEN last_sync ELSE 0 END,
		host = ?, port = ?, username = ? WHERE account_id = ?`,
		config.Host, config.Port, config.Username, config.Host, config.Port, config.Username,
		config.Host, config.Port, config.Username, id)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrIMAPAccountMissing
	}
	if _, err := tx.ExecContext(ctx, "UPDATE accounts SET address = ? WHERE id = ?", config.Address, id); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.imapPool.invalidate(id)
	return nil
}

func (s *Store) density(ctx context.Context) (string, error) {
	var density string
	err := s.db.QueryRowContext(ctx, "SELECT value FROM mail_preferences WHERE id = 'density'").Scan(&density)
	if errors.Is(err, sql.ErrNoRows) {
		return "compact", nil
	}
	return density, err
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
