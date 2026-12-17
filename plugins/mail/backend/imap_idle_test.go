package backend

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

func TestIdleSignalsAndCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	listener, roots := fixtureTLS(t)
	user := imapmemserver.NewUser(fixtureUser, fixturePassword)
	if err := user.Create(inboxName, nil); err != nil {
		t.Fatal(err)
	}
	mem := imapmemserver.New()
	mem.AddUser(user)
	server := imapserver.New(&imapserver.Options{
		Caps: imap.CapSet{imap.CapIMAP4rev1: {}, imap.CapIdle: {}},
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
	events, done := make(chan struct{}, 8), make(chan error, 1)
	go func() {
		done <- watchIMAPIdle(ctx, fixtureConfig(listener), fixturePassword, roots, func() {
			select {
			case events <- struct{}{}:
			default:
			}
		})
	}()
	wait := func() {
		t.Helper()
		select {
		case <-events:
		case err := <-done:
			t.Fatalf("IDLE stopped early: %v", err)
		case <-time.After(5*time.Second):
			t.Fatal("IDLE event missing")
		}
	}
	wait() // Subscription established.
	appendFixture(t, user, "Pushed mail")
	wait()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancel: %v", err)
		}
	case <-time.After(5*time.Second):
		t.Fatal("IDLE connection leaked")
	}
}

func TestIdleWakeCoalescesWithoutLosingLaterEvent(t *testing.T) {
	j := newAccountJobs(nil)
	defer j.shutdown(context.Background())
	w := &idleWatcher{}
	j.idleWatchers["a"] = w
	j.signalIdle("a", w)
	first := j.pendingIdle()["a"]
	j.signalIdle("a", w)
	j.ackIdle("a", first)
	second := j.pendingIdle()["a"]
	if first == 0 || second <= first || len(j.idleWake) != 1 {
		t.Fatal("later event lost")
	}
	j.ackIdle("a", second)
	if len(j.pendingIdle()) != 0 {
		t.Fatal("completed event not cleared")
	}
	j.signalIdle("a", &idleWatcher{})
	if len(j.pendingIdle()) != 0 {
		t.Fatal("stale watcher event accepted")
	}
}
