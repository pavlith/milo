package backend

import (
	"strings"
	"testing"
)

func TestMailHTMLSanitizerBlocksActiveAndRemoteContent(t *testing.T) {
	raw := `<html><head><meta http-equiv=refresh content="0;url=https://evil.invalid"><style>@import 'https://evil.invalid'</style></head>
<body onload=bad()><script>private script</script><svg><a xlink:href="javascript:bad()">bad</a></svg>
<iframe src=https://evil.invalid></iframe><form action=https://evil.invalid><input></form>
<p style="color:#123456;text-align:center;background-image:url(https://evil.invalid);position:fixed">Hello &amp; welcome</p>
<table background=https://evil.invalid><tr><td colspan=2 onclick=bad()>Cell</td></tr></table>
<a href="java&#x09;script:bad()">Click</a><a href=https://evil.invalid>Link</a>
<img src=https://evil.invalid/pixel srcset="https://evil.invalid/2 2x" alt="Logo">
<picture><source srcset=https://evil.invalid><img src=cid:logo></picture>
<div style="color:expression(bad());font-weight:bold">Bold</div></body></html>`
	got := sanitizeMailHTML(raw)
	for _, bad := range []string{"<script", "private script", "<svg", "<iframe", "<form", "onload", "onclick", "href=", "src=", "srcset=", "https://evil.invalid", "url(", "position:", "expression(", "<style", "<meta", "background="} {
		if strings.Contains(got.HTML, bad) {
			t.Fatalf("unsafe fragment %q in %s", bad, got.HTML)
		}
	}
	for _, want := range []string{"Hello &amp; welcome", "<table>", "colspan=\"2\"", "color:#123456;text-align:center", "font-weight:bold", "Logo"} {
		if !strings.Contains(got.HTML, want) {
			t.Fatalf("formatting lost %q in %s", want, got.HTML)
		}
	}
	if got.Images != 2 || got.Links != 2 || !strings.Contains(got.Text, "Hello & welcome") {
		t.Fatalf("projection: %+v", got)
	}
}

func TestMailHTMLSanitizerEscapingAndLimits(t *testing.T) {
	got := sanitizeMailHTML(`<p>&lt;img src=x onerror=bad()&gt;</p><svg><foreignObject><p>foreign</p></foreignObject></svg>`)
	if strings.Contains(got.HTML, "<img") || strings.Contains(got.HTML, "foreign") || !strings.Contains(got.HTML, "&lt;img") {
		t.Fatalf("escaped content became markup: %s", got.HTML)
	}
	got = sanitizeMailHTML("<p>"+strings.Repeat("&amp;", 5000)+"</p>")
	if !got.Partial || len(got.HTML) > maxSafeHTMLBytes || len(got.Text) > maxTextBytes {
		t.Fatalf("projection exceeded limit: %d %d %v", len(got.HTML), len(got.Text), got.Partial)
	}
	got = sanitizeMailHTML("<script>private html</script>")
	if got.HTML != "" || got.Text != "" {
		t.Fatalf("script rendered: %+v", got)
	}
}

func TestReaderSanitizesPrivateHTMLOnRead(t *testing.T) {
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
	raw := "<p>Formatted <b>mail</b></p><img src=https://tracker.invalid/pixel><script>secret</script>"
	details := &mimeDetails{HTML: raw, BodyAvailable: true, Partial: true}
	if err := store.saveInbox(ctx, account, inboxSnapshot{uidValidity: 42, messages: []Message{{MessageSummary: MessageSummary{UID: 1}, mime: details}}}); err != nil {
		t.Fatal(err)
	}
	folder := remoteFolderID(account, inboxName)
	page, err := store.ListMessages(ctx, folder, 0, 20)
	if err != nil || len(page.Messages) != 1 {
		t.Fatalf("message: %+v %v", page, err)
	}
	msg, err := store.ReadMessage(ctx, folder, page.Messages[0].ID)
	if err != nil || msg.HTMLBody != "<p>Formatted <b>mail</b></p>" || msg.TextBody != "Formatted mail" ||
		msg.BlockedImages != 1 || !msg.BodyPartial {
		t.Fatalf("reader projection: %+v %v", msg, err)
	}
	var stored string
	if err := store.db.QueryRowContext(ctx, "SELECT html_preview FROM message_mime WHERE message_id=?", msg.ID).Scan(&stored); err != nil || stored != raw {
		t.Fatalf("raw cache mutated: %q %v", stored, err)
	}
}
