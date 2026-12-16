package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/emersion/go-imap/v2"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// A body change must invalidate old content approvals even if the subject
// stays identical. Unread/flag changes do not alter the exported content.
const contentRevisionSchema = `
ALTER TABLE messages ADD COLUMN knowledge_revision INTEGER NOT NULL DEFAULT 1;
DROP TRIGGER messages_knowledge_update;
CREATE TRIGGER messages_knowledge_update AFTER UPDATE OF subject,text_body ON messages
WHEN old.subject != new.subject OR old.text_body != new.text_body BEGIN
 UPDATE messages SET knowledge_revision=old.knowledge_revision+1 WHERE id=new.id;
 INSERT INTO knowledge_index_changes(resource_id) VALUES(new.id)
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
INSERT INTO knowledge_index_changes(resource_id) SELECT id FROM messages WHERE true
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
`

const contentMetadataSchema = `
ALTER TABLE messages ADD COLUMN knowledge_recipients TEXT NOT NULL DEFAULT '';
ALTER TABLE messages ADD COLUMN knowledge_attachments TEXT NOT NULL DEFAULT '';
DROP TRIGGER messages_knowledge_update;
CREATE TRIGGER messages_knowledge_update AFTER UPDATE OF subject,sender,received_at,text_body,knowledge_recipients,knowledge_attachments ON messages
WHEN old.subject != new.subject OR old.sender != new.sender OR old.received_at != new.received_at
 OR old.text_body != new.text_body OR old.knowledge_recipients != new.knowledge_recipients
 OR old.knowledge_attachments != new.knowledge_attachments BEGIN
 UPDATE messages SET knowledge_revision=old.knowledge_revision+1 WHERE id=new.id;
 INSERT INTO knowledge_index_changes(resource_id) VALUES(new.id)
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
UPDATE messages SET knowledge_revision=knowledge_revision+1;
INSERT INTO knowledge_index_changes(resource_id) SELECT id FROM messages WHERE true
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
`

const maxKnowledgeMailItems = 12

func knowledgeRecipients(envelope *imap.Envelope) string {
	fields := make([]string, 0, maxKnowledgeMailItems)
	for _, group := range []struct {
		label     string
		addresses []imap.Address
	}{{"to", envelope.To}, {"cc", envelope.Cc}} {
		for _, address := range group.addresses {
			if addr := mailHeader(address.Addr()); addr != "" {
				if len(fields) == maxKnowledgeMailItems {
					return strings.Join(append(fields, "recipients: truncated"), "\n")
				}
				fields = append(fields, group.label+": "+addr)
			}
		}
	}
	if len(fields) == 0 {
		return "recipients: none in visible headers"
	}
	return strings.Join(fields, "\n")
}

func knowledgeAttachments(structure imap.BodyStructure) string {
	if structure == nil {
		return ""
	}
	fields := make([]string, 0, maxKnowledgeMailItems)
	structure.Walk(func(_ []int, part imap.BodyStructure) bool {
		if len(fields) > maxKnowledgeMailItems {
			return false
		}
		file, single := part.(*imap.BodyStructureSinglePart)
		disposition := part.Disposition()
		var filename string
		if single {
			filename = file.Filename()
		} else if disposition != nil {
			filename = disposition.Params["filename"]
		}
		if filename == "" && (disposition == nil || !strings.EqualFold(disposition.Value, "attachment")) {
			return true
		}
		if len(fields) == maxKnowledgeMailItems {
			fields = append(fields, "attachments: truncated")
			return false
		}
		label := "attachment: " + mailHeader(part.MediaType())
		if filename != "" {
			label += ", " + mailHeader(path.Base(strings.ReplaceAll(filename, `\`, "/")))
		}
		if single {
			label += fmt.Sprintf(", %d encoded bytes", file.Size)
		}
		fields = append(fields, label)
		return false
	})
	if len(fields) == 0 {
		return "attachments: none"
	}
	return strings.Join(fields, "\n")
}

// Select locally cached headers, attachment descriptors and plain text only.
// SQL bounds the body read before decoding. The normal sync supplies a message
// preview, so even an excerpt that fits the request can be incomplete.
func knowledgeContent(current func() (*Store, error)) func(context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
	return func(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
		var q protocol.ResourceContentRequest
		if protocol.Decode(input, &q) != nil || !q.Valid() || q.Ref.Owner != ID || q.Ref.Type != "message" {
			return protocol.IntegrationResult{}, invalidInput()
		}
		id, err := strconv.ParseInt(q.Ref.ID, 10, 64)
		if err != nil || id < 1 || strconv.FormatInt(id, 10) != q.Ref.ID {
			return protocol.IntegrationResult{}, invalidInput()
		}
		s, err := current()
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		var subject, sender, recipients, attachments, body string
		var receivedAt, revision int64
		err = s.db.QueryRowContext(ctx, `SELECT substr(subject,1,254),substr(sender,1,254),received_at,
 knowledge_recipients,knowledge_attachments,
 CASE WHEN knowledge_recipients != '' OR knowledge_attachments != '' THEN substr(text_body,1,?) ELSE '' END,
 knowledge_revision FROM messages WHERE id=?`, q.MaxBytes+1, id).
			Scan(&subject, &sender, &receivedAt, &recipients, &attachments, &body, &revision)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && strconv.FormatInt(revision, 10) != q.Revision) {
			return protocol.IntegrationResult{}, local.Unavailable()
		}
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		body = strings.Map(func(r rune) rune {
			if unicode.IsControl(r) && r != '\n' && r != '\t' {
				return ' '
			}
			return r
		}, strings.ReplaceAll(body, "\r\n", "\n"))
		fields := []string{"subject: " + mailHeader(subject), "sender: " + mailHeader(sender)}
		if receivedAt != 0 {
			fields = append(fields, "received: "+time.Unix(receivedAt, 0).UTC().Format(time.RFC3339))
		}
		if recipients == "" {
			recipients = "recipients: unavailable"
		}
		if attachments == "" {
			attachments = "attachments: unavailable"
		}
		fields = append(fields, recipients, attachments)
		if body == "" {
			fields = append(fields, "cached plain-text body: unavailable")
		} else {
			fields = append(fields, "cached plain-text body:\n"+body)
		}
		r, ok := protocol.BoundResourceFragment(q, "message", strings.Join(fields, "\n"), true)
		if !ok {
			return protocol.IntegrationResult{}, invalidInput()
		}
		value, err := json.Marshal(r)
		return protocol.IntegrationResult{Value: value}, err
	}
}
