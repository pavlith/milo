package backend

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const (
	fixtureUser     = "test-user"
	fixturePassword = "synthetic-imap-fixture"
)

func TestIMAPInboxSync(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	store, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.SeedDemo(ctx); err != nil {
		t.Fatal(err)
	}
	listener, roots := fixtureTLS(t)
	config := fixtureConfig(listener)
	user := imapmemserver.NewUser(fixtureUser, fixturePassword)
	if err := user.Create(inboxName, nil); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= inboxWindow+2; i++ {
		appendFixture(t, user, fmt.Sprintf("Message %d", i))
	}
	mem := imapmemserver.New()
	mem.AddUser(user)
	server := imapserver.New(&imapserver.Options{
		NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			return mem.NewSession(), nil, nil
		},
	})
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, net.ErrClosed) {
			t.Errorf("fixture server: %v", err)
		}
	}()
	t.Cleanup(func() { _ = server.Close() })

	id, err := store.AddIMAPAccount(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.AddIMAPAccount(ctx, config); !errors.Is(err, ErrIMAPAccountExists) {
		t.Fatalf("duplicate account: %v", err)
	}
	credentials := fixtureSecret{id: id, password: fixturePassword}
	if err := store.SyncInbox(ctx, id, credentials); !errors.Is(err, ErrIMAPConnection) {
		t.Fatalf("untrusted TLS server: %v", err)
	}
	if err := store.syncInbox(ctx, id, fixtureSecret{id: id, password: "wrong"}, roots); !errors.Is(err, ErrIMAPLogin) {
		t.Fatalf("invalid password: %v", err)
	}
	if err := store.syncInbox(ctx, demoAccount, credentials, roots); !errors.Is(err, ErrIMAPAccountMissing) {
		t.Fatalf("demo account sync: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	sync := func() {
		t.Helper()
		if err := store.syncInbox(ctx, id, credentials, roots); err != nil {
			t.Fatal(err)
		}
	}
	readPage := func() Page {
		t.Helper()
		page, err := store.ListMessages(ctx, "imap-inbox-"+id, 0, MaxPageSize)
		if err != nil {
			t.Fatal(err)
		}
		return page
	}
	sync()
	page := readPage()
	if len(page.Messages) != inboxWindow || page.Messages[0].UID != inboxWindow+2 || page.Messages[inboxWindow-1].UID != 3 {
		t.Fatalf("unexpected inbox window: %+v", page)
	}
	first := page.Messages[0]
	oldest := page.Messages[len(page.Messages)-1]
	message, err := store.ReadMessage(ctx, first.FolderID, first.ID)
	if err != nil || message.TextBody != "A plaintext fixture.\r\n" || !message.Unread {
		t.Fatalf("unexpected message: %+v, %v", message, err)
	}
	var recipients, attachments string
	if err := store.db.QueryRowContext(ctx, "SELECT knowledge_recipients,knowledge_attachments FROM messages WHERE id=?", first.ID).
		Scan(&recipients, &attachments); err != nil || recipients != "to: reader@example.invalid\ncc: copy@example.invalid" || attachments != "attachments: none" {
		t.Fatalf("unexpected knowledge headers: %q, %q, %v", recipients, attachments, err)
	}
	// Exercise actual verified flag writes, then re-sync from the server.
	if err := store.setUnread(ctx, first.FolderID, []int64{first.ID}, false, credentials, roots); err != nil {
		t.Fatal(err)
	}
	if err := store.setFavorite(ctx, first.FolderID, []int64{first.ID}, true, credentials, roots); err != nil {
		t.Fatal(err)
	}
	sync()
	if got := readPage().Messages[0]; got.ID != first.ID || got.Unread || !got.Flagged {
		t.Fatalf("remote flags not retained: %+v", got)
	}
	if err := store.setUnread(ctx, first.FolderID, []int64{first.ID}, true, credentials, roots); err != nil {
		t.Fatal(err)
	}
	if err := store.setFavorite(ctx, first.FolderID, []int64{first.ID}, false, credentials, roots); err != nil {
		t.Fatal(err)
	}
	sync()
	if got := readPage().Messages[0]; !got.Unread || got.Flagged {
		t.Fatalf("remote flags not cleared: %+v", got)
	}
	if err := store.setUnread(ctx, first.FolderID, []int64{first.ID}, false, fixtureSecret{id: id, password: "wrong"}, roots); !errors.Is(err, ErrIMAPLogin) {
		t.Fatalf("failed flag update: %v", err)
	}
	if got := readPage().Messages[0]; !got.Unread {
		t.Fatal("failed remote operation changed cache")
	}
	var validity uint32
	if err := store.db.QueryRowContext(ctx, "SELECT uid_validity FROM folders WHERE id=?", first.FolderID).Scan(&validity); err != nil {
		t.Fatal(err)
	}
	if err := store.storeMessageFlag(ctx, id, config, fixturePassword, roots, inboxName, validity^1, []uint32{first.UID}, imap.FlagSeen, true); !errors.Is(err, ErrMessageStale) {
		t.Fatalf("stale UIDVALIDITY accepted: %v", err)
	}
	client, err := imapclient.DialTLS(listener.Addr().String(), &imapclient.Options{TLSConfig: &tls.Config{RootCAs: roots}})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if err := client.Login(fixtureUser, fixturePassword).Wait(); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Select(inboxName, nil).Wait(); err != nil {
		t.Fatal(err)
	}
	if err := client.Store(imap.UIDSetNum(imap.UID(first.UID)), &imap.StoreFlags{
		Op: imap.StoreFlagsAdd, Flags: []imap.Flag{imap.FlagSeen},
	}, nil).Close(); err != nil {
		t.Fatal(err)
	}
	if err := client.Store(imap.UIDSetNum(imap.UID(oldest.UID)), &imap.StoreFlags{
		Op: imap.StoreFlagsAdd, Flags: []imap.Flag{imap.FlagSeen, imap.FlagFlagged},
	}, nil).Close(); err != nil {
		t.Fatal(err)
	}
	appendFixture(t, user, "New message")
	sync()
	page = readPage()
	if len(page.Messages) != inboxWindow+3 || page.Messages[1].ID != first.ID || page.Messages[1].Unread ||
		page.Messages[inboxWindow].ID != oldest.ID || page.Messages[inboxWindow].Unread || !page.Messages[inboxWindow].Flagged {
		t.Fatalf("stable identity, retained history and flag reconciliation failed: %+v", page)
	}
	if err := client.Store(imap.UIDSetNum(imap.UID(oldest.UID)), &imap.StoreFlags{
		Op: imap.StoreFlagsAdd, Flags: []imap.Flag{imap.FlagDeleted},
	}, nil).Close(); err != nil {
		t.Fatal(err)
	}
	if err := client.Expunge().Close(); err != nil {
		t.Fatal(err)
	}
	_ = client.Close()
	sync()
	if _, err := store.ReadMessage(ctx, oldest.FolderID, oldest.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expunged cached message retained: %v", err)
	}
	page = readPage()
	if len(page.Messages) != inboxWindow+2 {
		t.Fatalf("unexpected count after expunge: %d", len(page.Messages))
	}
	reused := page.Messages[inboxWindow-1]
	if err := store.syncInbox(ctx, id, fixtureSecret{id: id, password: "wrong"}, roots); !errors.Is(err, ErrIMAPLogin) {
		t.Fatalf("invalid password on resync: %v", err)
	}
	if unchanged := readPage(); len(unchanged.Messages) != inboxWindow+2 || unchanged.Messages[0] != page.Messages[0] {
		t.Fatalf("failed sync changed the inbox: %+v", unchanged)
	}
	if err := user.Delete(inboxName); err != nil {
		t.Fatal(err)
	}
	if err := user.Create(inboxName, nil); err != nil {
		t.Fatal(err)
	}
	for i := uint32(1); i <= reused.UID; i++ {
		appendFixture(t, user, "New mailbox")
	}
	sync()
	page = readPage()
	if len(page.Messages) != int(reused.UID) || page.Messages[0].UID != reused.UID ||
		page.Messages[0].ID <= first.ID || page.Messages[0].Subject != "New mailbox" {
		t.Fatalf("UIDVALIDITY reset: %+v", page)
	}
	if _, err := store.ReadMessage(ctx, reused.FolderID, reused.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("old message resolved after UIDVALIDITY changed: %v", err)
	}
	if demo, err := store.ListMessages(ctx, "milo-demo-inbox", 0, 30); err != nil || len(demo.Messages) != 2 {
		t.Fatalf("demo inbox changed: %+v, %v", demo, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	handler := Handler()
	if err := handler.Activate(ctx, nil, protocol.Init{ID: ID, DataDir: dir}); err != nil {
		t.Fatal(err)
	}
	defer handler.Deactivate(ctx)
	data, err := handler.QueryData(ctx, ID, protocol.DataRequest{
		ID:    ID + ".message",
		Input: json.RawMessage(fmt.Sprintf(`{"folderId":%q,"id":%d}`, page.Messages[0].FolderID, page.Messages[0].ID)),
	})
	if err != nil {
		t.Fatal(err)
	}
	var readBack Message
	if err := json.Unmarshal(data, &readBack); err != nil || readBack.Subject != "New mailbox" {
		t.Fatalf("synced message unavailable through Mail handler: %+v, %v", readBack, err)
	}
}

func TestIMAPSyncCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	store, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	listener, roots := fixtureTLS(t)
	id, err := store.AddIMAPAccount(ctx, fixtureConfig(listener))
	if err != nil {
		t.Fatal(err)
	}
	ready := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			ready <- err
			return
		}
		defer conn.Close()
		ready <- conn.(*tls.Conn).HandshakeContext(ctx)
		<-ctx.Done() // Withhold the IMAP greeting.
	}()
	credentials := fixtureSecret{id: id, password: fixturePassword}
	done := make(chan error, 1)
	go func() { done <- store.syncInbox(ctx, id, credentials, roots) }()
	select {
	case err := <-ready:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("IMAP client did not connect")
	}
	if err := store.syncInbox(ctx, id, credentials, roots); !errors.Is(err, ErrIMAPSyncRunning) {
		t.Fatalf("concurrent sync: %v", err)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled sync: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancellation did not interrupt the IMAP socket")
	}
	if folders, err := store.ListFolders(t.Context(), "", 30); err != nil || len(folders.Folders) != 0 {
		t.Fatalf("cancelled sync created folders: %+v, %v", folders, err)
	}
}

func TestInitialSchemaAccounts(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.SeedDemo(ctx); err != nil {
		t.Fatal(err)
	}
	if page, err := store.ListMessages(ctx, "milo-demo-inbox", 0, 10); err != nil || len(page.Messages) != 2 {
		t.Fatalf("demo messages: %+v, %v", page, err)
	}
	config := IMAPConfig{Address: "test@example.invalid", Host: "IMAP.EXAMPLE.INVALID.", Username: fixtureUser}
	id, err := store.AddIMAPAccount(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	var host string
	var port uint16
	if err := store.db.QueryRowContext(ctx, `SELECT host, port FROM imap_accounts WHERE account_id=?`, id).Scan(&host, &port); err != nil || host != "imap.example.invalid" || port != 993 {
		t.Fatalf("unexpected account configuration: %s:%d, %v", host, port, err)
	}
	config.Host = "https://imap.example.invalid"
	if _, err := store.AddIMAPAccount(ctx, config); !errors.Is(err, ErrInvalidIMAPAccount) {
		t.Fatalf("URL accepted as a host: %v", err)
	}
}

func TestIMAPPlaintextPreview(t *testing.T) {
	for _, test := range []struct{ name, raw, expected string }{
		{"multipart alternative", "Content-Type: multipart/alternative; boundary=example\r\n\r\n" +
			"--example\r\nContent-Type: text/html\r\n\r\n<p>HTML</p>\r\n" +
			"--example\r\nContent-Type: text/plain; charset=iso-8859-1\r\n" +
			"Content-Transfer-Encoding: quoted-printable\r\n\r\nCaf=E9\r\n--example--\r\n", "Café"},
		{"HTML only", "Content-Type: text/html\r\n\r\n<p>HTML</p>", ""},
		{"named text attachment", "Content-Type: text/plain; name=notes.txt\r\nContent-Disposition: inline\r\n\r\nAttachment data", ""},
		{"ambiguous disposition", "Content-Type: text/plain\r\nContent-Disposition: inline\r\nContent-Disposition: attachment\r\n\r\nAttachment data", ""},
		{"implicit digest attachment", "Content-Type: multipart/digest; boundary=example\r\n\r\n" +
			"--example\r\n\r\nSubject: Forwarded\r\n\r\nAttachment data\r\n--example--\r\n", ""},
		{"attached multipart", "Content-Type: multipart/mixed; boundary=example\r\n\r\n" +
			"--example\r\nContent-Type: multipart/mixed; boundary=attached\r\nContent-Disposition: attachment\r\n\r\n" +
			"--attached\r\nContent-Type: text/plain\r\n\r\nAttachment data\r\n--attached--\r\n" +
			"--example\r\nContent-Type: text/plain\r\n\r\nMessage body\r\n--example--\r\n", "Message body"},
		{"text limit", "\r\nx" + strings.Repeat("é", maxTextBytes/2), "x" + strings.Repeat("é", maxTextBytes/2-1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			if result := parseMIMEPreview(strings.NewReader(test.raw)).Text; result != test.expected {
				t.Fatalf("plaintext preview length %d, want %d", len(result), len(test.expected))
			}
		})
	}
}

type fixtureSecret struct {
	CredentialStore
	id, password string
}

func (s fixtureSecret) Get(_ context.Context, id string) ([]byte, error) {
	if s.id != id {
		return nil, ErrCredentialUnavailable
	}
	return []byte(s.password), nil
}

func fixtureTLS(t *testing.T) (net.Listener, *x509.CertPool) {
	t.Helper()
	fixture := httptest.NewTLSServer(nil)
	cert := fixture.TLS.Certificates[0]
	roots := x509.NewCertPool()
	roots.AddCert(fixture.Certificate())
	fixture.Close()
	listener, err := tls.Listen("tcp4", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return listener, roots
}

func fixtureConfig(listener net.Listener) IMAPConfig {
	return IMAPConfig{
		Address: "test@example.invalid", Host: "127.0.0.1", Port: uint16(listener.Addr().(*net.TCPAddr).Port), Username: fixtureUser,
	}
}

type fixtureLiteral struct{ *strings.Reader }

func (l fixtureLiteral) Size() int64 { return l.Reader.Size() }

func appendFixture(t *testing.T, user *imapmemserver.User, subject string) {
	t.Helper()
	payload := "From: sender@example.invalid\r\nTo: reader@example.invalid\r\nCc: copy@example.invalid\r\nBcc: private@example.invalid\r\nSubject: " + subject + "\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n\r\nA plaintext fixture.\r\n"
	if _, err := user.Append(inboxName, fixtureLiteral{strings.NewReader(payload)}, &imap.AppendOptions{Time: time.Now()}); err != nil {
		t.Fatal(err)
	}
}

func TestIMAPFolderDiscoveryAndMove(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	listener, roots := fixtureTLS(t)
	config := fixtureConfig(listener)
	user := imapmemserver.NewUser(fixtureUser, fixturePassword)
	for _, name := range []string{inboxName, "Projects"} {
		if err := user.Create(name, nil); err != nil {
			t.Fatal(err)
		}
	}
	appendFixture(t, user, "Move fixture")
	mem := imapmemserver.New()
	mem.AddUser(user)
	server := imapserver.New(&imapserver.Options{
		Caps: imap.CapSet{imap.CapIMAP4rev1: {}, imap.CapMove: {}, imap.CapUIDPlus: {}},
		NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			return mem.NewSession(), nil, nil
		},
	})
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, net.ErrClosed) {
			t.Errorf("fixture: %v", err)
		}
	}()
	t.Cleanup(func() { _ = server.Close() })
	account, err := store.AddIMAPAccount(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	credentials := fixtureSecret{id: account, password: fixturePassword}
	if err := store.syncInbox(ctx, account, credentials, roots); err != nil {
		t.Fatal(err)
	}
	folders, err := store.listFolders(ctx, account, "", 20)
	if err != nil || len(folders.Folders) != 2 {
		t.Fatalf("catalog: %+v, %v", folders, err)
	}
	source, target := remoteFolderID(account, inboxName), remoteFolderID(account, "Projects")
	if folders.Folders[0].ID != source {
		t.Fatalf("INBOX not first: %+v", folders)
	}
	page, err := store.ListMessages(ctx, source, 0, 20)
	if err != nil || len(page.Messages) != 1 {
		t.Fatalf("source: %+v, %v", page, err)
	}
	id := page.Messages[0].ID
	if err := store.moveMessage(ctx, source, target, id, credentials, roots); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ReadMessage(ctx, source, id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("source cached after move: %v", err)
	}
	if err := store.syncMailbox(ctx, account, target, credentials, roots); err != nil {
		t.Fatal(err)
	}
	page, err = store.ListMessages(ctx, target, 0, 20)
	if err != nil || len(page.Messages) != 1 || page.Messages[0].Subject != "Move fixture" {
		t.Fatalf("destination: %+v, %v", page, err)
	}
	if err := store.setUnread(ctx, target, []int64{page.Messages[0].ID}, false, credentials, roots); err != nil {
		t.Fatal(err)
	}
	if err := store.syncMailbox(ctx, account, target, credentials, roots); err != nil {
		t.Fatal(err)
	}
	page, err = store.ListMessages(ctx, target, 0, 20)
	if err != nil || len(page.Messages) != 1 || page.Messages[0].Unread {
		t.Fatalf("folder read flag: %+v, %v", page, err)
	}
	if err := store.syncInbox(ctx, account, credentials, roots); err != nil {
		t.Fatal(err)
	}
	page, err = store.ListMessages(ctx, source, 0, 20)
	if err != nil || len(page.Messages) != 0 {
		t.Fatalf("remote source: %+v, %v", page, err)
	}
}
