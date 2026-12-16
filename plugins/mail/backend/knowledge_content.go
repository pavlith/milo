package backend

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"unicode"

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

// Export only stored plain text; never HTML, attachments, sender credentials,
// account settings or network content. SQL bounds the read before decoding.
func knowledgeContent(current func() (*Store, error)) func(context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
	return func(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
		var q protocol.ResourceContentRequest
		if protocol.Decode(input, &q) != nil || !q.Valid() || q.Ref.Owner != ID || q.Ref.Type != "message" {
			return protocol.IntegrationResult{}, invalidInput()
		}
		id, err := strconv.ParseInt(q.Ref.ID, 10, 64)
		if err != nil || id < 1 || strconv.FormatInt(id, 10) != q.Ref.ID { return protocol.IntegrationResult{}, invalidInput() }
		s, err := current()
		if err != nil { return protocol.IntegrationResult{}, err }
		var text string
		var revision int64
		var partial bool
		err = s.db.QueryRowContext(ctx, "SELECT substr(text_body,1,?),knowledge_revision,length(CAST(text_body AS BLOB))>? FROM messages WHERE id=?", q.MaxBytes+1, q.MaxBytes, id).Scan(&text, &revision, &partial)
		if err != nil { return protocol.IntegrationResult{}, err }
		if strconv.FormatInt(revision,10) != q.Revision { return protocol.IntegrationResult{}, local.Unavailable() }
		text = strings.Map(func(r rune) rune {
			if unicode.IsControl(r) && r != '\n' && r != '\t' { return ' ' }
			return r
		}, text)
		r, ok := protocol.BoundResourceContent(q, text, partial)
		if !ok { return protocol.IntegrationResult{}, invalidInput() }
		value, err := json.Marshal(r)
		return protocol.IntegrationResult{Value: value}, err
	}
}
