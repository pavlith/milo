package backend

import (
	"context"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

func TestIMAPPoolReuseAndInvalidation(t *testing.T) {
	listener, roots := fixtureTLS(t)
	mem := imapmemserver.New()
	mem.AddUser(imapmemserver.NewUser(fixtureUser, fixturePassword))
	var sessions atomic.Int32
	server := imapserver.New(&imapserver.Options{
		NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			sessions.Add(1)
			return mem.NewSession(), nil, nil
		},
	})
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, net.ErrClosed) {
			t.Errorf("fixture server: %v", err)
		}
	}()
	t.Cleanup(func() { _ = server.Close() })
	p := newIMAPSessionPool()
	defer p.close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	config := fixtureConfig(listener)
	first, release, err := p.acquire(ctx, "one", config, fixturePassword, roots)
	if err != nil {
		t.Fatal(err)
	}
	wait, stop := context.WithCancel(ctx)
	stop()
	if _, _, err := p.acquire(wait, "one", config, fixturePassword, roots); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled acquisition: %v", err)
	}
	release(true)
	second, release, err := p.acquire(ctx, "one", config, fixturePassword, roots)
	if err != nil {
		t.Fatal(err)
	}
	if first != second || sessions.Load() != 1 {
		t.Fatal("authenticated connection not reused")
	}
	release(true)
	if _, _, err := p.acquire(ctx, "one", config, "wrong", roots); !errors.Is(err, ErrIMAPLogin) {
		t.Fatalf("changed credential reused old authentication: %v", err)
	}
	third, release, err := p.acquire(ctx, "one", config, fixturePassword, roots)
	if err != nil {
		t.Fatal(err)
	}
	release(true)
	p.invalidate("one")
	fourth, release, err := p.acquire(ctx, "one", config, fixturePassword, roots)
	if err != nil {
		t.Fatal(err)
	}
	if third == fourth {
		t.Fatal("invalidated connection reused")
	}
	release(false)
	p.close()
	if _, _, err := p.acquire(ctx, "one", config, fixturePassword, roots); !errors.Is(err, ErrIMAPConnection) {
		t.Fatalf("closed pool accepted lease: %v", err)
	}
}
