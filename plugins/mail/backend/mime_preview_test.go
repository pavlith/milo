package backend

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2"
)

func TestMIMEPreviewAlternativeAndRelatedRoot(t *testing.T) {
	raw := "References: <a@example.invalid> <b@example.invalid> <a@example.invalid>\r\n" +
		"Content-Type: multipart/alternative; boundary=alt\r\n\r\n" +
		"--alt\r\nContent-Type: text/plain; charset=iso-8859-1\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\nCaf=E9\r\n" +
		"--alt\r\nContent-Type: multipart/related; boundary=rel; start=\"<body>\"\r\n\r\n" +
		"--rel\r\nContent-Type: text/html\r\nContent-ID: <resource>\r\n\r\nWrong body\r\n" +
		"--rel\r\nContent-Type: text/html\r\nContent-ID: <body>\r\n\r\n<p>Cafe</p>\r\n--rel--\r\n--alt--\r\n"
	got := parseMIMEPreview(strings.NewReader(raw))
	if got.Text != "Café" || got.HTML != "<p>Cafe</p>" || got.Malformed ||
		!slices.Equal(got.References, []string{"a@example.invalid", "b@example.invalid"}) {
		t.Fatalf("alternative: %+v", got)
	}
}

func TestMIMEPreviewLimitsAndInvalidEncoding(t *testing.T) {
	got := parseMIMEPreview(strings.NewReader("Content-Type: text/html\r\n\r\n" + strings.Repeat("x", maxMessageBytes*2)))
	if !got.Partial || len(got.HTML) != maxHTMLBytes || got.Text != "" {
		t.Fatalf("unbounded HTML: %d %+v", len(got.HTML), got.Partial)
	}
	got = parseMIMEPreview(strings.NewReader("Content-Type: text/html\r\nContent-Transfer-Encoding: strange\r\n\r\n<script>bad</script>"))
	if !got.Malformed || got.HTML != "" || got.Text != "" {
		t.Fatalf("unknown encoding rendered: %+v", got)
	}
	got = parseMIMEPreview(strings.NewReader("Content-Type: text/html\r\nContent-Disposition: attachment\r\n\r\n<script>bad</script>"))
	if got.HTML != "" || got.Text != "" {
		t.Fatalf("attachment promoted to body: %+v", got)
	}
}

func TestMIMEPartSections(t *testing.T) {
	structure := &imap.BodyStructureMultiPart{Subtype: "mixed", Children: []imap.BodyStructure{
		&imap.BodyStructureMultiPart{Subtype: "alternative", Children: []imap.BodyStructure{
			&imap.BodyStructureSinglePart{Type: "text", Subtype: "plain"},
			&imap.BodyStructureSinglePart{Type: "text", Subtype: "html"},
		}},
		&imap.BodyStructureSinglePart{Type: "image", Subtype: "png", ID: "<logo>", Size: 42, Encoding: "BASE64", Params: map[string]string{"name": "../logo.png"}},
	}}
	parts, truncated := describeMIMEParts(structure)
	if truncated || len(parts) != 3 || parts[0].Section != "1.1" || parts[1].Section != "1.2" ||
		parts[2].Section != "2" || parts[2].Filename != "logo.png" || !parts[2].Attachment || !parts[2].Inline ||
		parts[2].ContentID != "logo" || parts[2].EncodedSize != 42 || parts[2].Encoding != "base64" {
		t.Fatalf("parts: %+v", parts)
	}
}

func TestPrivateMIMEStorageAndCascade(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, err := store.AddIMAPAccount(ctx, IMAPConfig{Address: "mail@example.invalid", Host: "mail.example.invalid", Username: "mail", Port: 993})
	if err != nil {
		t.Fatal(err)
	}
	details := &mimeDetails{MessageIdentifier: "message@example.invalid", HTML: "<script>private html</script>", BodyAvailable: true,
		Parts: []mimePart{{Section: "1", MediaType: "text/html"}}}
	snapshot := inboxSnapshot{uidValidity: 42, messages: []Message{{MessageSummary: MessageSummary{UID: 1}, TextBody: "safe text", mime: details}}}
	if err := store.saveInbox(ctx, account, snapshot); err != nil {
		t.Fatal(err)
	}
	folder := remoteFolderID(account, inboxName)
	page, err := store.ListMessages(ctx, folder, 0, 20)
	if err != nil || len(page.Messages) != 1 {
		t.Fatalf("message: %+v %v", page, err)
	}
	id := page.Messages[0].ID
	var html, identifier, parts string
	if err := store.db.QueryRowContext(ctx, "SELECT html_preview,message_identifier,parts_json FROM message_mime WHERE message_id=?", id).Scan(&html, &identifier, &parts); err != nil || html != details.HTML || identifier != details.MessageIdentifier || !strings.Contains(parts, "text/html") {
		t.Fatalf("private cache: %q %q %q %v", html, identifier, parts, err)
	}
	msg, err := store.ReadMessage(ctx, folder, id)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(msg)
	if err != nil || strings.Contains(string(raw), "private html") || strings.Contains(string(raw), "message@example.invalid") {
		t.Fatalf("private data exposed: %s %v", raw, err)
	}
	if err := store.saveInbox(ctx, account, inboxSnapshot{uidValidity: 43}); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM message_mime").Scan(&count); err != nil || count != 0 {
		t.Fatalf("orphaned MIME cache: %d %v", count, err)
	}
}
