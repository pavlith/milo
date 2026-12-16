package backend

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestMailContentRevision(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, stmt := range []string{
		"INSERT INTO accounts VALUES ('a','private-account@example.invalid')",
		"INSERT INTO folders VALUES ('f','a','INBOX',1)",
		"INSERT INTO messages(folder_id,uid,subject,sender,received_at,unread,text_body) VALUES ('f',1,'Subject','sender@example.invalid',1,1,'Private body')",
	} {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	current := func() (*Store, error) { return s, nil }
	ref := protocol.ResourceRef{Owner: ID, Type: "message", ID: "1"}
	q := protocol.ResourceContentRequest{Version: protocol.ResourceContentVersion, Ref: ref, Revision: "1", MaxBytes: 1024}
	raw, _ := json.Marshal(q)
	reply, err := knowledgeContent(current)(ctx, raw)
	var content protocol.ResourceContent
	if err != nil || protocol.Decode(reply.Value, &content) != nil || !content.ValidFor(q) || !content.Partial ||
		!strings.Contains(content.Text, "cached plain-text body: unavailable") || strings.Contains(content.Text, "Private body") {
		t.Fatalf("old cache projection: %s %v", reply.Value, err)
	}

	// A subsequent sync binds the new cache fields to the resource revision.
	updates := []string{
		"UPDATE messages SET knowledge_recipients='to: reader@example.invalid', knowledge_attachments='attachments: none'",
		"UPDATE messages SET sender='new-sender@example.invalid'",
		"UPDATE messages SET received_at=2",
		"UPDATE messages SET text_body='Changed'",
	}
	for i, stmt := range updates {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
		if _, err := knowledgeContent(current)(ctx, raw); err == nil {
			t.Fatalf("old content revision accepted after update: %s", stmt)
		}
		q.Revision = strconv.Itoa(i + 2)
		raw, _ = json.Marshal(q)
		if _, err := knowledgeContent(current)(ctx, raw); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE messages SET unread=0"); err != nil {
		t.Fatal(err)
	}
	reply, err = knowledgeContent(current)(ctx, raw)
	want := "subject: Subject\nsender: new-sender@example.invalid\nreceived: 1970-01-01T00:00:02Z\nto: reader@example.invalid\nattachments: none\ncached plain-text body:\nChanged"
	if err != nil || protocol.Decode(reply.Value, &content) != nil || !content.ValidFor(q) ||
		content.FragmentID != "message" || content.Text != want || !content.Partial {
		t.Fatalf("current cache projection: %s %v", reply.Value, err)
	}
	refRaw, _ := json.Marshal(ref)
	projection, err := resolveKnowledge(current)(ctx, refRaw)
	var lookup protocol.ResourceLookup
	if err != nil || protocol.Decode(projection.Value, &lookup) != nil || !lookup.ValidFor(ref) ||
		lookup.Resource == nil || lookup.Resource.Revision != q.Revision {
		t.Fatalf("live message revision: %s %v", projection.Value, err)
	}
}

func TestMailKnowledgeAttachmentMetadata(t *testing.T) {
	attachment := &imap.BodyStructureSinglePart{Type: "application", Subtype: "pdf", Size: 42, Extended: &imap.BodyStructureSinglePartExt{
		Disposition: &imap.BodyStructureDisposition{Value: "ATTACHMENT", Params: map[string]string{"filename": "private/Report.pdf"}},
	}}
	parts := &imap.BodyStructureMultiPart{Subtype: "mixed", Children: []imap.BodyStructure{
		&imap.BodyStructureSinglePart{Type: "text", Subtype: "plain"}, attachment,
	}}
	if got := knowledgeAttachments(parts); got != "attachment: application/pdf, Report.pdf, 42 encoded bytes" {
		t.Fatalf("unexpected metadata: %q", got)
	}
	for range maxKnowledgeMailItems {
		parts.Children = append(parts.Children, attachment)
	}
	got := knowledgeAttachments(parts)
	if strings.Count(got, "attachment: application/pdf") != maxKnowledgeMailItems || !strings.HasSuffix(got, "attachments: truncated") {
		t.Fatalf("metadata exceeded the item limit: %q", got)
	}
}
