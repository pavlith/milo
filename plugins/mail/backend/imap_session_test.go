package backend

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

func TestIMAPSessionLifecycle(t *testing.T) {
	listener, roots := fixtureTLS(t)
	mem := imapmemserver.New()
	mem.AddUser(imapmemserver.NewUser(fixtureUser, fixturePassword))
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

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	config := fixtureConfig(listener)
	client, closeSession, err := openIMAPSession(ctx, config, fixturePassword, roots)
	if err != nil {
		t.Fatal(err)
	}
	defer closeSession()
	if err := client.Noop().Wait(); err != nil {
		t.Fatal(err)
	}
	cancel()
	done := make(chan error, 1)
	go func() { done <- client.Noop().Wait() }()
	// A command may race with cancellation and finish successfully. Keep
	// checking until the transport reports closure, bounded by the test.
	timeout := time.NewTimer(time.Second)
	defer timeout.Stop()
	for {
		select {
		case err := <-done:
			if err != nil {
				return
			}
			go func() { done <- client.Noop().Wait() }()
		case <-timeout.C:
			t.Fatal("cancellation did not close the IMAP session")
		}
	}
}
