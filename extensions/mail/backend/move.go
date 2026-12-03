package backend

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
	"net"
	"strconv"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

var (
	ErrMoveUnavailable = errors.New("server does not support native UID MOVE")
	ErrMoveFailed = errors.New("could not confirm message move")
)

// moveMessage accepts local IDs, never a renderer-supplied server name or UID.
// Only folders owned by the same account may be used.
func (s *Store) moveMessage(ctx context.Context, source, destination string, id int64, credentials CredentialStore, roots *x509.CertPool) error {
	if source == destination || source == "" || destination == "" || id <= 0 {
		return ErrMoveFailed
	}
	var account string
	if err := s.db.QueryRowContext(ctx,"SELECT account_id FROM folders WHERE id=?",source).Scan(&account); err != nil {
		return ErrMessageStale
	}
	if _, busy := s.inboxSyncs.LoadOrStore(account,struct{}{}); busy {
		return ErrIMAPSyncRunning
	}
	defer s.inboxSyncs.Delete(account)
	var name, target string
	var validity, uid uint32
	var remote, reset bool
	var config IMAPConfig
	err := s.db.QueryRowContext(ctx,`SELECT f.name,d.name,f.uid_validity,m.uid,i.account_id IS NOT NULL,
		COALESCE(i.reset_inbox,0),COALESCE(i.host,''),COALESCE(i.port,0),COALESCE(i.username,'')
		FROM messages m JOIN folders f ON m.folder_id=f.id
		JOIN folders d ON d.id=? AND d.account_id=f.account_id
		LEFT JOIN imap_accounts i ON i.account_id=f.account_id
		WHERE m.id=? AND f.id=? AND f.account_id=?`,destination,id,source,account).
		Scan(&name,&target,&validity,&uid,&remote,&reset,&config.Host,&config.Port,&config.Username)
	if errors.Is(err,sql.ErrNoRows) || reset { return ErrMessageStale }
	if err != nil { return err }
	if !remote {
		// Local synthetic mail uses a new destination UID, with no network.
		_, err := s.db.ExecContext(ctx,`UPDATE messages SET folder_id=?,uid=(SELECT COALESCE(MAX(uid),0)+1 FROM messages WHERE folder_id=?) WHERE id=? AND folder_id=?`,destination,destination,id,source)
		return err
	}
	if credentials == nil { return ErrCredentialUnavailable }
	password, err := credentials.Get(ctx,account)
	if err != nil || len(password)==0 { return ErrCredentialUnavailable }
	if err := nativeMove(ctx,config,string(password),roots,name,target,validity,uid); err != nil { return err }
	// Destination is not fabricated from the old UID. Its real UID and
	// contents are discovered when the user synchronizes that folder.
	result, err := s.db.ExecContext(ctx,"DELETE FROM messages WHERE id=? AND folder_id=?",id,source)
	if err != nil { return err }
	if count, err := result.RowsAffected(); err != nil || count != 1 { return ErrMoveFailed }
	return nil
}

func nativeMove(ctx context.Context, config IMAPConfig, password string, roots *x509.CertPool, source, destination string, validity, uid uint32) error {
	ctx,cancel := context.WithTimeout(ctx,30*time.Second)
	defer cancel()
	dialer := net.Dialer{Timeout:10*time.Second}
	conn,err := dialer.DialContext(ctx,"tcp",net.JoinHostPort(config.Host,strconv.Itoa(int(config.Port))))
	if err != nil { return ErrIMAPConnection }
	defer conn.Close()
	stop := context.AfterFunc(ctx,func(){ _ = conn.Close() })
	defer stop()
	secure := tls.Client(conn,&tls.Config{ServerName:config.Host,RootCAs:roots,MinVersion:tls.VersionTLS12})
	if err := secure.HandshakeContext(ctx); err != nil { return ErrIMAPConnection }
	client := imapclient.New(secure,nil)
	defer client.Close()
	if err := client.WaitGreeting(); err != nil { return ErrIMAPConnection }
	if err := client.Login(config.Username,password).Wait(); err != nil { return ErrIMAPLogin }
	selected,err := client.Select(source,nil).Wait()
	if err != nil || selected.UIDValidity != validity { return ErrMessageStale }
	// go-imap's Move can fall back to COPY/STORE/EXPUNGE. Never allow
	// that fallback, which could expunge unrelated messages.
	if !client.Caps().Has(imap.CapMove) { return ErrMoveUnavailable }
	set := imap.UIDSetNum(imap.UID(uid))
	exists := func() (bool,error) {
		fetch := client.Fetch(set,&imap.FetchOptions{UID:true})
		defer fetch.Close()
		found := false
		for data := fetch.Next(); data != nil; data = fetch.Next() {
			for item := data.Next(); item != nil; item = data.Next() {
				if value, ok := item.(imapclient.FetchItemDataUID); ok && uint32(value.UID)==uid { found = true }
			}
		}
		return found,fetch.Close()
	}
	if found,err := exists(); err != nil || !found { return ErrMessageStale }
	if _,err := client.Move(set,destination).Wait(); err != nil { return ErrMoveFailed }
	if found,err := exists(); err != nil || found { return ErrMoveFailed }
	return nil
}
