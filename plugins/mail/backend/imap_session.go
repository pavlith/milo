package backend

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"strconv"
	"time"

	"github.com/emersion/go-imap/v2/imapclient"
)

// openIMAPSession owns the transport setup shared by mailbox sync, flag
// updates and moves. The caller owns the operation deadline and must close
// the session. Cancellation interrupts even a blocked greeting or command.
// A session is not shared across operations; selected mailbox state remains
// private until an explicit, account-scoped connection pool is implemented.
func openIMAPSession(ctx context.Context, config IMAPConfig, password string, roots *x509.CertPool) (*imapclient.Client, func(), error) {
	dialer := net.Dialer{Timeout: 10 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(config.Host, strconv.Itoa(int(config.Port))))
	if err != nil {
		return nil, nil, ErrIMAPConnection
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	closeTransport := func() {
		stop()
		_ = conn.Close()
	}
	secure := tls.Client(conn, &tls.Config{
		ServerName: config.Host,
		RootCAs: roots,
		MinVersion: tls.VersionTLS12,
	})
	if err := secure.HandshakeContext(ctx); err != nil {
		closeTransport()
		return nil, nil, ErrIMAPConnection
	}
	client := imapclient.New(secure, nil)
	closeSession := func() {
		_ = client.Close()
		closeTransport()
	}
	if err := client.WaitGreeting(); err != nil {
		closeSession()
		return nil, nil, ErrIMAPConnection
	}
	if err := client.Login(config.Username, password).Wait(); err != nil {
		closeSession()
		return nil, nil, ErrIMAPLogin
	}
	return client, closeSession, nil
}
