package backend

import (
	"context"
	"database/sql"
	"encoding/json"
)

// Raw HTML is intentionally private. No reader RPC or knowledge projection
// reads this table until the sanitizer and safe content contract are ready.
const mimeMigration = `CREATE TABLE message_mime (
	message_id INTEGER PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE,
	message_identifier TEXT NOT NULL DEFAULT '',
	in_reply_to TEXT NOT NULL DEFAULT '[]',
	references_json TEXT NOT NULL DEFAULT '[]',
	parts_json TEXT NOT NULL DEFAULT '[]',
	html_preview TEXT NOT NULL DEFAULT '',
	body_available INTEGER NOT NULL CHECK(body_available IN (0,1)),
	partial INTEGER NOT NULL CHECK(partial IN (0,1)),
	malformed INTEGER NOT NULL CHECK(malformed IN (0,1)),
	structure_truncated INTEGER NOT NULL CHECK(structure_truncated IN (0,1))
);`

type mimeDetails struct {
	MessageIdentifier string
	InReplyTo []string
	References []string
	Parts []mimePart
	HTML string
	BodyAvailable bool
	Partial bool
	Malformed bool
	StructureTruncated bool
}

func marshalMIMEList[T any](items []T) (string, error) {
	if items == nil {
		items = []T{}
	}
	raw, err := json.Marshal(items)
	return string(raw), err
}

func saveMIMEDetails(ctx context.Context, tx *sql.Tx, folder string, uid uint32, details mimeDetails) error {
	reply, err := marshalMIMEList(details.InReplyTo)
	if err != nil {
		return err
	}
	refs, err := marshalMIMEList(details.References)
	if err != nil {
		return err
	}
	parts, err := marshalMIMEList(details.Parts)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO message_mime
		(message_id,message_identifier,in_reply_to,references_json,parts_json,html_preview,body_available,partial,malformed,structure_truncated)
		VALUES((SELECT id FROM messages WHERE folder_id=? AND uid=?),?,?,?,?,?,?,?,?,?)
		ON CONFLICT(message_id) DO UPDATE SET
		message_identifier=excluded.message_identifier,in_reply_to=excluded.in_reply_to,
		references_json=excluded.references_json,parts_json=excluded.parts_json,
		html_preview=excluded.html_preview,body_available=excluded.body_available,
		partial=excluded.partial,malformed=excluded.malformed,structure_truncated=excluded.structure_truncated`,
		folder, uid, details.MessageIdentifier, reply, refs, parts, details.HTML,
		details.BodyAvailable, details.Partial, details.Malformed, details.StructureTruncated)
	return err
}
