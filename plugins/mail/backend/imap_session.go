package backend

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"strconv"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// openIMAPSession owns the transport setup shared by mailbox sync, flag
// updates and moves. The caller owns the operation deadline and must close
// the session. Cancellation interrupts even a blocked greeting or command.
// The pool supplies a connection-lifetime context, separate from a lease's
// operation context. No two operations may use a session concurrently.
func openIMAPSession(ctx context.Context, config IMAPConfig, password string, roots *x509.CertPool) (*imapclient.Client, func(), error) {
	return openIMAPSessionWithHandler(ctx, config, password, roots, nil)
}

func openIMAPSessionWithHandler(ctx context.Context, config IMAPConfig, password string, roots *x509.CertPool, handler *imapclient.UnilateralDataHandler) (*imapclient.Client, func(), error) {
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
		var verification *tls.CertificateVerificationError
		if errors.As(err, &verification) {
			return nil, nil, errors.Join(ErrIMAPConnection, errIMAPTLSVerification)
		}
		return nil, nil, ErrIMAPConnection
	}
	client := imapclient.New(secure, &imapclient.Options{UnilateralDataHandler: handler})
	closeSession := func() {
		_ = client.Close()
		closeTransport()
	}
	if err := client.WaitGreeting(); err != nil {
		closeSession()
		return nil, nil, ErrIMAPConnection
	}
	var authErr error
	if config.OAuth2 {
		if !client.Caps().Has(imap.Cap("AUTH=XOAUTH2")) {
			closeSession()
			return nil, nil, ErrOAuthUnsupported
		}
		authErr = client.Authenticate(&imapBearer{user:config.Username, token:password})
	} else {
		authErr = client.Login(config.Username, password).Wait()
	}
	if authErr != nil {
		closeSession()
		return nil, nil, classifyLoginFailure(authErr)
	}
	return client, closeSession, nil
}

 // Preserve the public error categories without exposing server response text.
func classifyLoginFailure(err error) error {
	var response *imap.Error
	if errors.As(err, &response) {
		switch response.Code {
		case imap.ResponseCodeAuthenticationFailed, imap.ResponseCodeAuthorizationFailed,
			imap.ResponseCodeExpired, imap.ResponseCodePrivacyRequired, imap.ResponseCodeNoPerm:
			return ErrIMAPLogin
		case "":
			if response.Type == imap.StatusResponseTypeNo {
				return ErrIMAPLogin
			}
		}
	}
	return ErrIMAPConnection
}
