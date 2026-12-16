package backend

import (
	"cmp"
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-message"
	_ "github.com/emersion/go-message/charset"
)

const (
	inboxName       = "INBOX"
	inboxWindow     = 50
	maxMessageBytes = 32 << 10
	maxTextBytes    = 8 << 10
)

var (
	ErrIMAPSyncRunning = errors.New("IMAP sync already running for this account")
	ErrIMAPConnection  = errors.New("could not establish a verified TLS connection to the IMAP server")
	ErrIMAPLogin       = errors.New("IMAP sign-in failed")
	ErrIMAPInbox       = errors.New("could not read a complete IMAP inbox snapshot")
)

// SyncInbox replaces the account's cached window with the newest INBOX
// messages. It opens INBOX read-only and uses the platform's trusted TLS roots.
func (s *Store) SyncInbox(ctx context.Context, accountID string, credentials CredentialStore) error {
	return s.syncInbox(ctx, accountID, credentials, nil)
}

func (s *Store) syncInbox(ctx context.Context, accountID string, credentials CredentialStore, roots *x509.CertPool) error {
	return s.syncMailbox(ctx, accountID, "", credentials, roots)
}

// syncMailbox discovers selectable folders on account sync; a specific
// folder sync loads only its bounded window.
func (s *Store) syncMailbox(ctx context.Context, accountID, folderID string, credentials CredentialStore, roots *x509.CertPool) error {
	if _, running := s.inboxSyncs.LoadOrStore(accountID, struct{}{}); running {
		return ErrIMAPSyncRunning
	}
	defer s.inboxSyncs.Delete(accountID)
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var config IMAPConfig
	err := s.db.QueryRowContext(ctx, `SELECT host, port, username FROM imap_accounts WHERE account_id = ?`, accountID).
		Scan(&config.Host, &config.Port, &config.Username)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrIMAPAccountMissing
	}
	if err != nil {
		return err
	}
	if credentials == nil {
		return ErrCredentialUnavailable
	}
	password, err := credentials.Get(ctx, accountID)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil || len(password) == 0 {
		return ErrCredentialUnavailable
	}
	name := inboxName
	if folderID != "" {
		var reset bool
		if err := s.db.QueryRowContext(ctx, `SELECT f.name,i.reset_inbox FROM folders f JOIN imap_accounts i ON i.account_id=f.account_id WHERE f.id=? AND f.account_id=?`, folderID, accountID).Scan(&name, &reset); err != nil {
			return ErrMessageStale
		}
		if reset && name != inboxName {
			return ErrMessageStale
		}
	}
	snapshot, err := fetchMailbox(ctx, config, string(password), roots, name, folderID == "" || name == inboxName)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return err
	}
	return s.saveMailbox(ctx, accountID, name, snapshot)
}

type inboxSnapshot struct {
	uidValidity uint32
	messages    []Message
	folders     []remoteFolder
}

func fetchInbox(ctx context.Context, config IMAPConfig, password string, roots *x509.CertPool) (inboxSnapshot, error) {
	return fetchMailbox(ctx, config, password, roots, inboxName, true)
}

func fetchMailbox(ctx context.Context, config IMAPConfig, password string, roots *x509.CertPool, name string, discover bool) (inboxSnapshot, error) {
	var snapshot inboxSnapshot
	dialer := net.Dialer{Timeout: 10 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(config.Host, strconv.Itoa(int(config.Port))))
	if err != nil {
		return snapshot, ErrIMAPConnection
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	secure := tls.Client(conn, &tls.Config{ServerName: config.Host, RootCAs: roots, MinVersion: tls.VersionTLS12})
	if err := secure.HandshakeContext(ctx); err != nil {
		return snapshot, ErrIMAPConnection
	}
	client := imapclient.New(secure, nil)
	defer client.Close()
	if err := client.WaitGreeting(); err != nil {
		return snapshot, ErrIMAPConnection
	}
	if err := client.Login(config.Username, password).Wait(); err != nil {
		return snapshot, ErrIMAPLogin
	}
	if discover {
		folders, err := discoverFolders(client)
		if err != nil {
			return snapshot, err
		}
		snapshot.folders = folders
	}
	selected, err := client.Select(name, &imap.SelectOptions{ReadOnly: true}).Wait()
	if err != nil || selected.UIDValidity == 0 {
		return snapshot, ErrIMAPInbox
	}
	snapshot.uidValidity = selected.UIDValidity
	if selected.NumMessages == 0 {
		return snapshot, nil
	}

	count := min(inboxWindow, selected.NumMessages)
	var sequence imap.SeqSet
	sequence.AddRange(selected.NumMessages-count+1, selected.NumMessages)
	section := &imap.FetchItemBodySection{Peek: true, Partial: &imap.SectionPartial{Size: maxMessageBytes}}
	fetch := client.Fetch(sequence, &imap.FetchOptions{
		UID: true, Flags: true, Envelope: true, InternalDate: true, BodySection: []*imap.FetchItemBodySection{section},
		BodyStructure: &imap.FetchItemBodyStructure{Extended: true},
	})
	defer fetch.Close()
	seen := make(map[uint32]bool, count)
	snapshot.messages = make([]Message, 0, count)
	for message := fetch.Next(); message != nil; message = fetch.Next() {
		value := readIMAPMessage(message)
		if value.UID == 0 || seen[value.UID] || len(snapshot.messages) >= int(count) {
			return inboxSnapshot{}, ErrIMAPInbox
		}
		seen[value.UID] = true
		snapshot.messages = append(snapshot.messages, value)
	}
	if err := fetch.Close(); err != nil || len(snapshot.messages) != int(count) {
		return inboxSnapshot{}, ErrIMAPInbox
	}
	slices.SortFunc(snapshot.messages, func(a, b Message) int { return cmp.Compare(a.UID, b.UID) })
	return snapshot, nil
}

func readIMAPMessage(data *imapclient.FetchMessageData) Message {
	var message Message
	for item := data.Next(); item != nil; item = data.Next() {
		switch item := item.(type) {
		case imapclient.FetchItemDataUID:
			message.UID = uint32(item.UID)
		case imapclient.FetchItemDataFlags:
			message.Unread = !slices.Contains(item.Flags, imap.FlagSeen)
			message.Flagged = slices.Contains(item.Flags, imap.FlagFlagged)
		case imapclient.FetchItemDataInternalDate:
			message.ReceivedAt = item.Time.Unix()
		case imapclient.FetchItemDataEnvelope:
			if item.Envelope != nil {
				message.Subject = mailHeader(item.Envelope.Subject)
				if len(item.Envelope.From) != 0 {
					message.From = mailHeader(item.Envelope.From[0].Addr())
				}
				message.knowledgeRecipients = knowledgeRecipients(item.Envelope)
			}
		case imapclient.FetchItemDataBodyStructure:
			message.knowledgeAttachments = knowledgeAttachments(item.BodyStructure)
		case imapclient.FetchItemDataBodySection:
			if item.Literal != nil {
				message.TextBody = plaintextPreview(io.LimitReader(item.Literal, maxMessageBytes))
			}
		}
	}
	return message
}

func mailHeader(value string) string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)
	return boundedUTF8(strings.TrimSpace(value), 254)
}

func plaintextPreview(input io.Reader) string {
	entity, err := message.Read(input)
	if err != nil {
		return ""
	}
	text, _ := readPlaintextEntity(entity, 16)
	return text
}

func readPlaintextEntity(entity *message.Entity, depth int) (string, bool) {
	if depth == 0 || len(entity.Header.Values("Content-Type")) > 1 || len(entity.Header.Values("Content-Disposition")) > 1 {
		return "", false
	}
	mediaType, typeParams, err := entity.Header.ContentType()
	disposition, dispositionParams, dispositionErr := entity.Header.ContentDisposition()
	if err != nil || (dispositionErr != nil && entity.Header.Has("Content-Disposition")) ||
		strings.EqualFold(disposition, "attachment") || typeParams["name"] != "" || dispositionParams["filename"] != "" {
		return "", false
	}
	if mediaType == "text/plain" {
		// The raw prefix can end in the middle of a MIME part or encoding unit.
		text, _ := io.ReadAll(io.LimitReader(entity.Body, maxTextBytes))
		return boundedUTF8(string(text), maxTextBytes), true
	}
	// A digest's implicit child type is message/rfc822. Skip the digest so
	// forwarded message parts cannot be mistaken for this message's body.
	if mediaType == "multipart/digest" {
		return "", false
	}
	parts := entity.MultipartReader()
	if parts == nil {
		return "", false
	}
	defer parts.Close()
	for {
		part, err := parts.NextPart()
		if err != nil {
			return "", false
		}
		if text, found := readPlaintextEntity(part, depth-1); found {
			return text, true
		}
	}
}

func boundedUTF8(value string, limit int) string {
	value = strings.ToValidUTF8(value, "\uFFFD")
	if len(value) > limit {
		for !utf8.RuneStart(value[limit]) {
			limit--
		}
		value = value[:limit]
	}
	return value
}

func (s *Store) saveInbox(ctx context.Context, accountID string, snapshot inboxSnapshot) error {
	return s.saveMailbox(ctx, accountID, inboxName, snapshot)
}

func (s *Store) saveMailbox(ctx context.Context, accountID, name string, snapshot inboxSnapshot) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var folderID string
	var validity uint32
	var reset bool
	if err := tx.QueryRowContext(ctx, "SELECT reset_inbox FROM imap_accounts WHERE account_id = ?", accountID).Scan(&reset); err != nil {
		return err
	}
	if reset && name != inboxName {
		return ErrMessageStale
	}
	if reset {
		// Connection identity changed. No old remote UID may survive.
		if _, err := tx.ExecContext(ctx, "DELETE FROM folders WHERE account_id=? AND name<>?", accountID, inboxName); err != nil {
			return err
		}
	}
	if snapshot.folders != nil {
		if err := saveFolderCatalog(ctx, tx, accountID, snapshot.folders); err != nil {
			return err
		}
	}
	err = tx.QueryRowContext(ctx, `SELECT id, uid_validity FROM folders WHERE account_id = ? AND name = ?`, accountID, name).
		Scan(&folderID, &validity)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		folderID = remoteFolderID(accountID, name)
		_, err = tx.ExecContext(ctx, `INSERT INTO folders (id, account_id, name, uid_validity) VALUES (?, ?, ?, ?)`,
			folderID, accountID, name, snapshot.uidValidity)
	case err == nil && (validity != snapshot.uidValidity || reset):
		if _, err := tx.ExecContext(ctx, `DELETE FROM messages WHERE folder_id = ?`, folderID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE folders SET uid_validity = ? WHERE id = ?`, snapshot.uidValidity, folderID)
	}
	if err != nil {
		return err
	}
	uids := make([]uint32, 0, len(snapshot.messages))
	for _, message := range snapshot.messages {
		if _, err := tx.ExecContext(ctx, `INSERT INTO messages (folder_id, uid, subject, sender, received_at, unread, flagged, text_body, knowledge_recipients, knowledge_attachments)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(folder_id, uid) DO UPDATE SET subject=excluded.subject, sender=excluded.sender,
				received_at=excluded.received_at, unread=excluded.unread, flagged=excluded.flagged, text_body=excluded.text_body,
				knowledge_recipients=excluded.knowledge_recipients, knowledge_attachments=excluded.knowledge_attachments`,
			folderID, message.UID, message.Subject, message.From, message.ReceivedAt, message.Unread, message.Flagged, message.TextBody,
			message.knowledgeRecipients, message.knowledgeAttachments); err != nil {
			return err
		}
		uids = append(uids, message.UID)
	}
	encoded, err := json.Marshal(uids)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM messages WHERE folder_id = ? AND uid NOT IN (SELECT value FROM json_each(?))`,
		folderID, string(encoded)); err != nil {
		return err
	}
	if name == inboxName {
		if _, err := tx.ExecContext(ctx, "UPDATE imap_accounts SET last_sync = ?, reset_inbox = 0 WHERE account_id = ?",
			time.Now().Unix(), accountID); err != nil {
			return err
		}
	}
	return tx.Commit()
}
