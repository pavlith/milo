package backend

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"sync"
	"time"

	"github.com/emersion/go-imap/v2/imapclient"
)

// Mail currently serializes operations per account. Keep one exclusive
// connection per account until the sync engine needs parallel folder leases.
const imapIdleTimeout = 2 * time.Minute

type imapSessionKey struct {
	host, username string
	port uint16
	oauth2 bool
	roots *x509.CertPool
	credential [sha256.Size]byte
}

type imapPoolSlot struct {
	key imapSessionKey
	busy bool
	cancel context.CancelFunc
	client *imapclient.Client
	closeSession func()
	timer *time.Timer
	idleGeneration uint64
}

type imapSessionPool struct {
	mu sync.Mutex
	slots map[string]*imapPoolSlot
	changed chan struct{}
	closed bool
	salt string
}

func newIMAPSessionPool() *imapSessionPool {
	return &imapSessionPool{
		slots: make(map[string]*imapPoolSlot),
		changed: make(chan struct{}),
		salt: rand.Text(),
	}
}

func (p *imapSessionPool) key(config IMAPConfig, password string, roots *x509.CertPool) imapSessionKey {
	// Never retain the raw credential. A per-pool keyed digest also prevents
	// a changed credential from accidentally reusing an authenticated client.
	mac := hmac.New(sha256.New, []byte(p.salt))
	_, _ = mac.Write([]byte(password))
	var digest [sha256.Size]byte
	copy(digest[:], mac.Sum(nil))
	return imapSessionKey{host: config.Host, username: config.Username, port: config.Port, oauth2:config.OAuth2, roots: roots, credential: digest}
}

func (p *imapSessionPool) signalLocked() {
	close(p.changed)
	p.changed = make(chan struct{})
}

// removeLocked invalidates a slot and cancels its socket, even during login.
// An active lease owns cleanup of the client; an idle slot has no owner.
func (p *imapSessionPool) removeLocked(account string, slot *imapPoolSlot) {
	delete(p.slots, account)
	if slot.timer != nil {
		slot.timer.Stop()
	}
	slot.cancel()
	p.signalLocked()
}

func (p *imapSessionPool) invalidate(account string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if slot := p.slots[account]; slot != nil {
		p.removeLocked(account, slot)
	}
}

func (p *imapSessionPool) close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	p.closed = true
	for account, slot := range p.slots {
		p.removeLocked(account, slot)
	}
	p.signalLocked()
}

// acquire returns an exclusive lease. The release argument indicates whether
// the operation completed successfully. Failed or cancelled operations always
// discard their connection. Only a failed pre-operation NOOP may reconnect;
// mutation commands themselves are never retried here.
func (p *imapSessionPool) acquire(ctx context.Context, account string, config IMAPConfig, password string, roots *x509.CertPool) (*imapclient.Client, func(bool), error) {
	key := p.key(config, password, roots)
	for {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return nil, nil, ErrIMAPConnection
		}
		slot := p.slots[account]
		if slot != nil && slot.busy {
			changed := p.changed
			p.mu.Unlock()
			select {
			case <-ctx.Done():
				return nil, nil, ctx.Err()
			case <-changed:
				continue
			}
		}
		if slot != nil && slot.key != key {
			p.removeLocked(account, slot)
			slot = nil
		}
		var lifetime context.Context
		fresh := slot == nil
		if fresh {
			var cancel context.CancelFunc
			lifetime, cancel = context.WithCancel(context.Background())
			slot = &imapPoolSlot{key: key, cancel: cancel}
			p.slots[account] = slot
		}
		slot.busy = true
		if slot.timer != nil {
			slot.timer.Stop()
			slot.timer = nil
		}
		p.mu.Unlock()

		stop := context.AfterFunc(ctx, slot.cancel)
		var once sync.Once
		release := func(success bool) {
			once.Do(func() {
				reusable := stop() && ctx.Err() == nil && success
				p.mu.Lock()
				if reusable && !p.closed && p.slots[account] == slot {
					slot.busy = false
					slot.idleGeneration++
					generation := slot.idleGeneration
					slot.timer = time.AfterFunc(imapIdleTimeout, func() {
						p.mu.Lock()
						defer p.mu.Unlock()
						if p.slots[account] == slot && !slot.busy && slot.idleGeneration == generation {
							p.removeLocked(account, slot)
						}
					})
					p.signalLocked()
					p.mu.Unlock()
					return
				}
				if p.slots[account] == slot {
					p.removeLocked(account, slot)
				}
				p.mu.Unlock()
				slot.cancel()
				if slot.closeSession != nil {
					slot.closeSession()
				}
			})
		}
		if fresh {
			client, closeSession, err := openIMAPSession(lifetime, config, password, roots)
			if err != nil {
				release(false)
				if ctx.Err() != nil {
					return nil, nil, ctx.Err()
				}
				return nil, nil, err
			}
			slot.client, slot.closeSession = client, closeSession
		} else if err := slot.client.Noop().Wait(); err != nil {
			release(false)
			continue
		}
		p.mu.Lock()
		valid := !p.closed && p.slots[account] == slot
		p.mu.Unlock()
		if ctx.Err() != nil || !valid {
			release(false)
			if ctx.Err() != nil {
				return nil, nil, ctx.Err()
			}
			return nil, nil, ErrIMAPConnection
		}
		return slot.client, release, nil
	}
}
