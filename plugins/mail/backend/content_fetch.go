package backend

import (
	"bytes"
	"context"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"errors"
	"io"
	"mime/quotedprintable"
	"strconv"
	"strings"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

const (
	maxHydrateBytes = 1 << 20
	maxAttachmentBytes = 8 << 20
	maxEncodedAttachmentBytes = 12 << 20
	maxAttachmentCacheBytes = 64 << 20
)

var (
	ErrMailContent = errors.New("could not load message content")
	ErrMailContentLimit = errors.New("message content exceeds the supported limit")
)

type messageLocation struct {
	account, name string
	uid, validity uint32
	config IMAPConfig
}

func (s *Store) contentLocation(ctx context.Context, folder string, id int64) (messageLocation, error) {
	var v messageLocation
	err := s.db.QueryRowContext(ctx, `SELECT f.account_id,f.name,m.uid,f.uid_validity,a.host,a.port,a.username
		FROM messages m JOIN folders f ON m.folder_id=f.id
		JOIN imap_accounts a ON a.account_id=f.account_id
		WHERE m.id=? AND f.id=? AND a.reset_inbox=0`, id, folder).
		Scan(&v.account, &v.name, &v.uid, &v.validity, &v.config.Host, &v.config.Port, &v.config.Username)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrMessageStale
	}
	return v, err
}

// Resolve a real mailbox twice, then hold the existing account operation
// lease through network and commit. No stale UID can address another account.
func (s *Store) withContentSession(ctx context.Context, folder string, id int64, credentials CredentialStore, roots *x509.CertPool, work func(*imapclient.Client, messageLocation) error) error {
	v, err := s.contentLocation(ctx, folder, id)
	if err != nil {
		return err
	}
	if _, busy := s.inboxSyncs.LoadOrStore(v.account, struct{}{}); busy {
		return ErrIMAPSyncRunning
	}
	defer s.inboxSyncs.Delete(v.account)
	current, err := s.contentLocation(ctx, folder, id)
	if err != nil || current != v {
		return ErrMessageStale
	}
	if credentials == nil {
		return ErrCredentialUnavailable
	}
	password, err := credentials.Get(ctx, v.account)
	if err != nil || len(password) == 0 {
		return ErrCredentialUnavailable
	}
	client, release, err := s.imapPool.acquire(ctx, v.account, v.config, string(password), roots)
	if err != nil {
		return err
	}
	success := false
	defer func() { release(success) }()
	selected, err := client.Select(v.name, &imap.SelectOptions{ReadOnly: true}).Wait()
	if err != nil {
		return ErrMailContent
	}
	if selected.UIDValidity != v.validity {
		return ErrMessageStale
	}
	err = work(client, v)
	success = err == nil
	return err
}

type fetchedContent struct {
	body []byte
	size int64
	structure imap.BodyStructure
	envelope *imap.Envelope
}

// Only accept exactly one requested UID and one matching literal. Never
// Collect an unbounded body from an untrusted server.
func fetchContent(client *imapclient.Client, uid uint32, section *imap.FetchItemBodySection, limit int) (fetchedContent, error) {
	var result fetchedContent
	result.size = -1
	options := &imap.FetchOptions{UID: true, RFC822Size: true, Envelope: true,
		BodyStructure: &imap.FetchItemBodyStructure{Extended: true}}
	if section != nil {
		options.BodySection = []*imap.FetchItemBodySection{section}
	}
	fetch := client.Fetch(imap.UIDSetNum(imap.UID(uid)), options)
	defer fetch.Close()
	item := fetch.Next()
	if item == nil {
		return result, ErrMessageStale
	}
	var actualUID uint32
	foundBody := false
	for data := item.Next(); data != nil; data = item.Next() {
		switch value := data.(type) {
		case imapclient.FetchItemDataUID:
			actualUID = uint32(value.UID)
		case imapclient.FetchItemDataRFC822Size:
			result.size = value.Size
		case imapclient.FetchItemDataEnvelope:
			result.envelope = value.Envelope
		case imapclient.FetchItemDataBodyStructure:
			result.structure = value.BodyStructure
		case imapclient.FetchItemDataBodySection:
			if section == nil || foundBody || value.Literal == nil || !value.MatchCommand(section) {
				return result, ErrMailContent
			}
			foundBody = true
			body, err := io.ReadAll(io.LimitReader(value.Literal, int64(limit+1)))
			if err != nil {
				return result, ErrMailContent
			}
			if len(body) > limit {
				return result, ErrMailContentLimit
			}
			result.body = body
		}
	}
	if fetch.Next() != nil || fetch.Close() != nil || actualUID != uid ||
		result.structure == nil || result.envelope == nil || result.size < 0 ||
		(section != nil && !foundBody) {
		return result, ErrMailContent
	}
	return result, nil
}

func (s *Store) hydrateContent(ctx context.Context, folder string, id int64, credentials CredentialStore, roots *x509.CertPool) error {
	return s.withContentSession(ctx, folder, id, credentials, roots, func(client *imapclient.Client, v messageLocation) error {
		section := &imap.FetchItemBodySection{Peek: true, Partial: &imap.SectionPartial{Size: maxHydrateBytes}}
		fetched, err := fetchContent(client, v.uid, section, maxHydrateBytes)
		if err != nil {
			return err
		}
		if int64(len(fetched.body)) != min(fetched.size, int64(maxHydrateBytes)) {
			return ErrMailContent
		}
		preview := parseMIMEContent(bytes.NewReader(fetched.body), maxHydrateBytes)
		if preview.Malformed {
			return ErrMailContent
		}
		parts, truncated := describeMIMEParts(fetched.structure)
		details := mimeDetails{MessageIdentifier: cleanMessageIdentifier(fetched.envelope.MessageID),
			InReplyTo: boundedMessageIdentifiers(fetched.envelope.InReplyTo), References: preview.References,
			ResponseHeaders: captureResponseHeaders(fetched.envelope),
			Parts: parts, HTML: preview.HTML, BodyAvailable: true, Hydrated: true,
			Partial: preview.Partial || fetched.size > int64(len(fetched.body)), StructureTruncated: truncated}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		result, err := tx.ExecContext(ctx, `UPDATE messages SET text_body=?,knowledge_recipients=?,knowledge_attachments=?
			WHERE id=? AND folder_id=? AND uid=?`, preview.Text, knowledgeRecipients(fetched.envelope),
			formatKnowledgeAttachments(true, parts, truncated), id, folder, v.uid)
		if err != nil {
			return err
		}
		if n, err := result.RowsAffected(); err != nil || n != 1 {
			return ErrMessageStale
		}
		if err := saveMIMEDetails(ctx, tx, folder, v.uid, details); err != nil {
			return err
		}
		return tx.Commit()
	})
}

func parseMIMESection(section string) ([]int, bool) {
	if len(section) == 0 || len(section) > 80 {
		return nil, false
	}
	fields := strings.Split(section, ".")
	if len(fields) > maxMIMEDepth {
		return nil, false
	}
	parts := make([]int, 0, len(fields))
	for _, field := range fields {
		n, err := strconv.Atoi(field)
		if err != nil || n <= 0 || n > maxMIMEParts || strconv.Itoa(n) != field {
			return nil, false
		}
		parts = append(parts, n)
	}
	return parts, true
}

func decodeAttachment(raw []byte, encoding string) ([]byte, error) {
	var reader io.Reader = bytes.NewReader(raw)
	switch strings.ToLower(encoding) {
	case "", "7bit", "8bit", "binary":
	case "base64":
		reader = base64.NewDecoder(base64.StdEncoding.Strict(), reader)
	case "quoted-printable":
		reader = quotedprintable.NewReader(reader)
	default:
		return nil, ErrMailContent
	}
	data, err := io.ReadAll(io.LimitReader(reader, maxAttachmentBytes+1))
	if err != nil {
		return nil, ErrMailContent
	}
	if len(data) > maxAttachmentBytes {
		return nil, ErrMailContentLimit
	}
	return data, nil
}

func (s *Store) prepareAttachment(ctx context.Context, folder string, id int64, section string, credentials CredentialStore, roots *x509.CertPool) error {
	path, ok := parseMIMESection(section)
	if !ok {
		return ErrMailContent
	}
	return s.withContentSession(ctx, folder, id, credentials, roots, func(client *imapclient.Client, v messageLocation) error {
		meta, err := fetchContent(client, v.uid, nil, 0)
		if err != nil {
			return err
		}
		parts, _ := describeMIMEParts(meta.structure)
		var selected *mimePart
		for i := range parts {
			if parts[i].Section == section && parts[i].Attachment && parts[i].HasEncodedSize {
				selected = &parts[i]
				break
			}
		}
		if selected == nil {
			return ErrMailContent
		}
		if selected.EncodedSize > maxEncodedAttachmentBytes {
			return ErrMailContentLimit
		}
		request := &imap.FetchItemBodySection{Part: path, Peek: true, Partial: &imap.SectionPartial{Size: int64(selected.EncodedSize)+1}}
		fetched, err := fetchContent(client, v.uid, request, maxEncodedAttachmentBytes)
		if err != nil {
			return err
		}
		if len(fetched.body) != int(selected.EncodedSize) {
			return ErrMailContent
		}
		// Validate the second response's descriptor too; a malformed server
		// must not silently substitute another MIME part.
		fresh, _ := describeMIMEParts(fetched.structure)
		matches := false
		for _, part := range fresh {
			if part == *selected {
				matches = true
				break
			}
		}
		if !matches {
			return ErrMailContent
		}
		data, err := decodeAttachment(fetched.body, selected.Encoding)
		if err != nil {
			return err
		}
		return s.cacheAttachment(ctx, folder, id, *selected, data)
	})
}
