package backend

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestDesktopActivationReportsPreReleaseSchema(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	const file = "contacts.sqlite"
	const previous = schema + cardDAVSchema
	db, err := local.OpenSQLite(ctx, dir, file, previous)
	must(t, err)
	_, err = db.ExecContext(ctx, "INSERT INTO contact_groups (id,name,name_key,revision) VALUES ('g','Saved','saved',1); PRAGMA application_id=0; PRAGMA user_version=2")
	must(t, err)
	must(t, db.Close())

	err = DesktopHandler().Activate(ctx, nil, protocol.Init{ID: ID, DataDir: dir})
	var failure *protocol.Error
	if !errors.As(err, &failure) || failure.Code != protocol.Incompatible ||
		!strings.Contains(failure.Message, "schema version 2 (missing release database identifier)") {
		t.Fatalf("expected a safe schema diagnostic, got %v", err)
	}

	db, err = sql.Open("sqlite", filepath.Join(dir, file))
	must(t, err)
	defer db.Close()
	var name string
	must(t, db.QueryRowContext(ctx, "SELECT name FROM contact_groups WHERE id='g'").Scan(&name))
	if name != "Saved" {
		t.Fatalf("rejected profile changed: %q", name)
	}
}

func TestSQLiteMigrationRollbackAndJournalMode(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	const baseline = "CREATE TABLE sample (id INTEGER PRIMARY KEY)"
	const upgrade = "ALTER TABLE sample ADD COLUMN label TEXT NOT NULL DEFAULT ''"
	open := func(migrations ...string) (*sql.DB, error) {
		return local.OpenSQLite(ctx, dir, "test #.sqlite", baseline, migrations...)
	}
	if db, err := open(upgrade, "INVALID SQL"); err == nil {
		db.Close()
		t.Fatal("broken initial migration succeeded")
	}
	db, err := open()
	must(t, err)
	_, err = db.ExecContext(ctx, "INSERT INTO sample (id) VALUES (7)")
	must(t, err)
	must(t, db.Close())
	if db, err := open(upgrade, "INVALID SQL"); err == nil {
		db.Close()
		t.Fatal("broken upgrade succeeded")
	}
	db, err = open()
	must(t, err)
	var (
		id, version, foreignKeys int
		mode                     string
	)
	must(t, db.QueryRowContext(ctx, "SELECT id FROM sample").Scan(&id))
	must(t, db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version))
	must(t, db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode))
	must(t, db.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys))
	if id != 7 || version != 1 || mode != "wal" || foreignKeys != 1 {
		t.Fatalf("reopened row %d, schema %d, journal %s, foreign keys %d", id, version, mode, foreignKeys)
	}
	must(t, db.Close())
	db, err = open(upgrade)
	must(t, err)
	defer db.Close()
	var label string
	must(t, db.QueryRowContext(ctx, "SELECT label FROM sample WHERE id=7").Scan(&label))
	must(t, db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version))
	if version != 2 || label != "" {
		t.Fatalf("upgraded schema %d with label %q", version, label)
	}
}

func TestContactDirectory(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	store, err := Open(ctx, dir)
	must(t, err)
	t.Cleanup(func() { _ = store.Close() })

	org := Contact{ID: newID(), Kind: Organization, Name: "Студия"}
	must(t, store.Save(ctx, org))
	group := ContactGroup{ID: newID(), Name: "Команда"}
	must(t, store.SaveGroup(ctx, group))

	first := Contact{ID: newID(), Kind: Person, Name: "Анна", Organization: org.ID, Favorite: true, Groups: []string{group.ID},
		Channels: []ContactChannel{{Kind: "email", Value: "anna@example.test"}, {Kind: "phone", Value: "+7 123 456"}}}
	must(t, store.Save(ctx, first))
	if store.Save(ctx, first) == nil {
		t.Fatal("duplicate creation succeeded")
	}
	second := Contact{ID: newID(), Kind: Person, Name: "Анна П.", Notes: "Example",
		Channels: []ContactChannel{{Kind: "phone", Value: "7123456"}, {Kind: "email", Value: "other@example.test"}}}
	must(t, store.Save(ctx, second))
	page, err := store.List(ctx, ListRequest{Search: "АННА СтУдИя", Organization: org.ID, Group: group.ID, Favorite: true, Kind: Person})
	must(t, err)
	if len(page.Items) != 1 || page.Items[0].ID != first.ID {
		t.Fatalf("filtered directory: %+v", page)
	}
	matches, err := store.Duplicates(ctx, first.ID)
	must(t, err)
	if len(matches) != 1 || matches[0].ID != second.ID {
		t.Fatalf("duplicates: %+v", matches)
	}
	var avatar bytes.Buffer
	must(t, jpeg.Encode(&avatar, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil))
	avatar64 := base64.StdEncoding.EncodeToString(avatar.Bytes())
	must(t, store.SaveAvatar(ctx, EntryRef{second.ID, 1}, avatar64))
	if store.Merge(ctx, EntryRef{first.ID, 1}, EntryRef{second.ID, 1}) == nil {
		t.Fatal("stale merge succeeded")
	}
	must(t, store.Merge(ctx, EntryRef{first.ID, 1}, EntryRef{second.ID, 2}))
	merged, err := store.Contact(ctx, second.ID)
	must(t, err)
	if merged == nil || merged.ID != first.ID || len(merged.Channels) != 3 || merged.Notes != "Example" ||
		merged.Avatar != avatar64 || merged.Organization != org.ID || !merged.Favorite {
		t.Fatalf("merged contact: %+v", merged)
	}
	must(t, store.Batch(ctx, Batch{Operation: "unfavorite", Entries: []EntryRef{{first.ID, merged.Revision}}}))
	if store.Batch(ctx, Batch{Operation: "delete", Entries: []EntryRef{{org.ID, 1}, {first.ID, 1}}}) == nil {
		t.Fatal("stale bulk operation succeeded")
	}
	after, err := store.Contact(ctx, first.ID)
	must(t, err)
	if after == nil || after.Organization != org.ID || after.Favorite {
		t.Fatalf("rollback: %+v", after)
	}
	must(t, store.DeleteGroup(ctx, group.ID, 1))
	after, err = store.Contact(ctx, first.ID)
	must(t, err)
	if len(after.Groups) != 0 {
		t.Fatalf("group was not removed: %+v", after)
	}
	must(t, store.Batch(ctx, Batch{Operation: "delete", Entries: []EntryRef{{org.ID, 1}, {first.ID, after.Revision}}}))
	must(t, store.Close())
	store, err = Open(ctx, dir)
	must(t, err)
	gone, err := store.Contact(ctx, second.ID)
	must(t, err)
	if gone != nil {
		t.Fatalf("deleted contact returned after reopen: %+v", gone)
	}
}

func TestCursorAndSender(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()
	for i := range pageSize + 2 {
		must(t, store.Save(ctx, Contact{ID: newID(), Kind: Person, Name: fmt.Sprintf("Person %02d", i)}))
	}
	first, err := store.List(ctx, ListRequest{Sort: "reverse"})
	must(t, err)
	next, err := store.List(ctx, ListRequest{Sort: "reverse", After: first.Next})
	must(t, err)
	if len(first.Items) != pageSize || len(next.Items) != 2 || next.Next != "" || next.Items[1].Name != "Person 00" {
		t.Fatalf("cursor pages: %+v %+v", first, next)
	}
	id, err := store.AddSender(ctx, "Ева", "Eva@example.test")
	must(t, err)
	same, err := store.AddSender(ctx, "Other name", "eva@example.test")
	must(t, err)
	matches, err := store.Recipients(ctx, "ева", false)
	must(t, err)
	if id != same || len(matches) != 1 || matches[0].Email != "Eva@example.test" || matches[0].Name != "Ева" {
		t.Fatalf("recipient lookup: %+v", matches)
	}
}

func TestRecipientSearchLimitsValidUniqueAddresses(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()
	for i := range recipientLimit + 1 {
		must(t, store.Save(ctx, Contact{ID: newID(), Kind: Person, Name: fmt.Sprintf("Аня %02d", i),
			Channels: []ContactChannel{{Kind: "email", Value: "invalid"}, {Kind: "email", Value: "same@example.test"}}}))
	}
	last := Contact{ID: newID(), Kind: Person, Name: "Аня Я",
		Channels: []ContactChannel{{Kind: "email", Value: "last@example.test"}}}
	must(t, store.Save(ctx, last))

	items, err := store.Recipients(ctx, "АНЯ example.test", false)
	must(t, err)
	if len(items) != 2 || items[0].Email != "same@example.test" || items[1].ID != last.ID {
		t.Fatalf("recipient suggestions: %+v", items)
	}
	matches, err := store.Recipients(ctx, "same@example.test", true)
	must(t, err)
	if len(matches) != recipientLimit {
		t.Fatalf("exact lookup should retain distinct contacts: %+v", matches)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDesktopSearchIncludesAllTypesWithinLimit(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()

	for i := range pageSize + 2 {
		must(t, store.Save(ctx, Contact{ID: newID(), Kind: Person, Name: fmt.Sprintf("Команда %02d", i)}))
	}
	org := Contact{ID: newID(), Kind: Organization, Name: "Команда Организация"}
	group := ContactGroup{ID: newID(), Name: "Команда Поставщики"}
	must(t, store.Save(ctx, org))
	must(t, store.SaveGroup(ctx, group))

	results, err := directorySearch(store, ctx, protocol.Query{Query: "КОМАНДА", Limit: 3})
	must(t, err)
	if len(results) != 3 || results[0].Icon != "contact" || results[1].Icon != "building" || results[2].Icon != "folder" ||
		results[1].Action.Args["resource"] != org.ID || results[2].Action.ID != ID+".browse" ||
		results[2].Action.Args["resource"] != "group:"+group.ID {
		t.Fatalf("unexpected categorized search results: %+v", results)
	}
	must(t, store.DeleteGroup(ctx, group.ID, 1))
	results, err = directorySearch(store, ctx, protocol.Query{Query: "команда поставщики", Limit: 3})
	must(t, err)
	if len(results) != 0 {
		t.Fatalf("deleted group still appears in search: %+v", results)
	}
}

func TestContactDraftCommitsAvatarWithRevisionCheckedFields(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()

	contact := Contact{ID: newID(), Kind: Person, Name: "Draft"}
	ref := EntryRef{ID: contact.ID}
	var buffer bytes.Buffer
	must(t, jpeg.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil))
	avatar := base64.StdEncoding.EncodeToString(buffer.Bytes())
	token := newID()
	must(t, store.stageAvatar(ctx, avatarStageRequest{ref, token, avatar}))
	missing, err := store.Contact(ctx, contact.ID)
	must(t, err)
	if missing != nil {
		t.Fatal("staging an avatar created a contact")
	}

	must(t, store.saveDraft(ctx, saveDraftRequest{contact, token}))
	saved, err := store.Contact(ctx, contact.ID)
	must(t, err)
	if saved == nil || saved.Revision != 1 || saved.Avatar != avatar || saved.Name != contact.Name {
		t.Fatalf("draft save: %+v", saved)
	}

	token = newID()
	must(t, store.stageAvatar(ctx, avatarStageRequest{ref, token, ""}))
	contact.Name = "Stale edit"
	if err := store.saveDraft(ctx, saveDraftRequest{contact, token}); err == nil {
		t.Fatal("stale draft committed")
	}
	saved, err = store.Contact(ctx, contact.ID)
	must(t, err)
	if saved.Name != "Draft" || saved.Avatar != avatar {
		t.Fatalf("stale draft changed fields or avatar: %+v", saved)
	}
}

func TestVCardInterchange(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	raw := "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Иван Иванов\r\nEMAIL:ivan@example.test\r\nTEL:+31 123456\r\nNOTE:Line one\\nLine two\r\nEND:VCARD\r\n"
	token := newID()
	_, err = s.ImportVCard(ctx, vcardRequest{Command: "begin", Token: token})
	must(t, err)
	_, err = s.ImportVCard(ctx, vcardRequest{Command: "write", Token: token, Data: base64.StdEncoding.EncodeToString([]byte(raw))})
	must(t, err)
	preview, err := s.ImportVCard(ctx, vcardRequest{Command: "preview", Token: token})
	must(t, err)
	if preview.Count != 1 {
		t.Fatal(preview)
	}
	p, err := s.List(ctx, ListRequest{})
	must(t, err)
	if len(p.Items) != 0 {
		t.Fatal("preview modified address book")
	}
	_, err = s.ImportVCard(ctx, vcardRequest{Command: "commit", Token: token})
	must(t, err)
	p, err = s.List(ctx, ListRequest{})
	must(t, err)
	if len(p.Items) != 1 || p.Items[0].Name != "Иван Иванов" {
		t.Fatal(p)
	}
	c, err := s.Contact(ctx, p.Items[0].ID)
	must(t, err)
	if c.Notes != "Line one\nLine two" || len(c.Channels) != 2 {
		t.Fatal(c)
	}
	prepared, err := s.PrepareVCard(ctx, struct{}{})
	must(t, err)
	req := protocol.FileRequest{Resource: ID + ".settings", Options: []byte(`{"token":"` + prepared.Token + `"}`)}
	info, err := s.VCardInfo(ctx, req)
	must(t, err)
	if info.Name != "contacts.vcf" {
		t.Fatal(info)
	}
	block, err := s.VCardRead(ctx, req)
	must(t, err)
	data, err := base64.StdEncoding.DecodeString(block.Data)
	must(t, err)
	cards, err := parseVCards(string(data))
	must(t, err)
	if len(cards) != 1 || cards[0].Name != c.Name || cards[0].Notes != c.Notes {
		t.Fatal(cards)
	}
	if _, err := parseVCards(raw + "BEGIN:VCARD\nVERSION:4.0\n"); err == nil {
		t.Fatal("incomplete card accepted")
	}
}

func TestVCardImportNeverOverwritesExistingUID(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	existing := Contact{ID: newID(), Kind: Person, Name: "Existing"}
	must(t, s.Save(ctx, existing))
	raw := "BEGIN:VCARD\r\nVERSION:4.0\r\nFN:Imported\r\nUID:" + existing.ID + "\r\nEND:VCARD\r\n"
	token := newID()
	_, err = s.ImportVCard(ctx, vcardRequest{Command: "begin", Token: token})
	must(t, err)
	_, err = s.ImportVCard(ctx, vcardRequest{Command: "write", Token: token, Data: base64.StdEncoding.EncodeToString([]byte(raw))})
	must(t, err)
	_, err = s.ImportVCard(ctx, vcardRequest{Command: "commit", Token: token})
	must(t, err)
	original, err := s.Contact(ctx, existing.ID)
	must(t, err)
	if original.Name != "Existing" || original.Revision != 1 {
		t.Fatal("import modified existing contact")
	}
	page, err := s.List(ctx, ListRequest{})
	must(t, err)
	if len(page.Items) != 2 {
		t.Fatal(page)
	}
}

func TestAmbiguousRecipientRequiresExplicitChoice(t *testing.T) {
	ctx:=t.Context()
	s,err:=Open(ctx,t.TempDir());must(t,err)
	defer s.Close()
	a,b:=newID(),newID()
	for _,id:=range []string{a,b}{
		must(t,s.Save(ctx,Contact{ID:id,Kind:Person,Name:id,Channels:[]ContactChannel{{Kind:"email",Value:"same@example.test"}}}))
	}
	if _,err:=s.AddSender(ctx,"New","same@example.test");err==nil{t.Fatal("ambiguous contact silently selected")}
	if _,err:=emailRecipients(true)(s,ctx,[]byte(`{"email":"same@example.test"}`));err==nil{t.Fatal("ambiguous open succeeded")}
	result,err:=emailRecipients(true)(s,ctx,[]byte(`{"email":"same@example.test","id":"`+b+`"}`))
	if err!=nil||result.Action==nil||result.Action.Args["resource"]!=b{t.Fatalf("explicit choice: %+v %v",result,err)}
	if _,err:=emailRecipients(true)(s,ctx,[]byte(`{"email":"other@example.test","id":"`+b+`"}`));err==nil{t.Fatal("stale email match opened")}
}
