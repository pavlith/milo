package backend

import (
	"context"
	"crypto/x509"
	"errors"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

const (
	maxIdleWatchers = 8
	idleWatchDuration = 10 * time.Minute
	idleSetupTimeout = 20 * time.Second
	idleRetryDelay = time.Minute
	idleUnsupportedDelay = 10 * time.Minute
)

var errIdleUnsupported = errors.New("IMAP IDLE unavailable")

type idleWatcher struct {
	config IMAPConfig
	cancel context.CancelFunc
	done chan struct{}
	retryAt time.Time // published by closing done
}

// Watch on a dedicated, read-only connection. Callbacks do not perform DB
// writes or IMAP commands; they only request a verified scheduler sync.
func watchIMAPIdle(ctx context.Context, config IMAPConfig, password string, roots *x509.CertPool, signal func()) error {
	lifetime, cancel := context.WithTimeout(ctx, idleWatchDuration)
	defer cancel()
	setup := time.AfterFunc(idleSetupTimeout, cancel)
	defer setup.Stop()
	handler := &imapclient.UnilateralDataHandler{
		Mailbox: func(data *imapclient.UnilateralDataMailbox) {
			if data.NumMessages != nil {
				signal()
			}
		},
		Expunge: func(uint32) { signal() },
		Fetch: func(msg *imapclient.FetchMessageData) {
			// Unilateral FETCH must be drained even though we do not trust
			// sequence numbers or flag data as authoritative local updates.
			for msg.Next() != nil {
			}
			signal()
		},
	}
	client, closeSession, err := openIMAPSessionWithHandler(lifetime, config, password, roots, handler)
	if err != nil {
		return err
	}
	defer closeSession()
	if !client.Caps().Has(imap.CapIdle) {
		return errIdleUnsupported
	}
	selected, err := client.Select(inboxName, &imap.SelectOptions{ReadOnly: true}).Wait()
	if err != nil || selected.UIDValidity == 0 {
		return ErrIMAPInbox
	}
	idle, err := client.Idle()
	if err != nil {
		return err
	}
	setup.Stop()
	// Close the gap between the last poll and subscribing to updates.
	signal()
	select {
	case <-lifetime.Done():
	case <-client.Closed():
	}
	// Cancellation closes the transport and interrupts a blocked DONE.
	if err := idle.Close(); err != nil && lifetime.Err() == nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if lifetime.Err() != nil {
		return nil
	}
	return ErrIMAPConnection
}

func (j *accountJobs) signalIdle(account string, watcher *idleWatcher) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.lifetime.Err() != nil || j.idleWatchers[account] != watcher {
		return
	}
	j.idleSequence++
	j.idlePending[account] = j.idleSequence
	select {
	case j.idleWake <- struct{}{}:
	default:
	}
}

func (j *accountJobs) pendingIdle() map[string]uint64 {
	j.mu.Lock()
	defer j.mu.Unlock()
	copy := make(map[string]uint64, len(j.idlePending))
	for account, sequence := range j.idlePending {
		copy[account] = sequence
	}
	return copy
}

func (j *accountJobs) ackIdle(account string, sequence uint64) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.idlePending[account] == sequence {
		delete(j.idlePending, account)
	}
}

type idleCandidate struct {
	account string
	config IMAPConfig
}

func (s *Store) idleCandidates(ctx context.Context) ([]idleCandidate, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT account_id,host,port,username FROM imap_accounts
		WHERE last_sync>0 AND reset_inbox=0 ORDER BY account_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var candidates []idleCandidate
	for rows.Next() {
		var c idleCandidate
		if err := rows.Scan(&c.account, &c.config.Host, &c.config.Port, &c.config.Username); err != nil {
			return nil, err
		}
		candidates = append(candidates, c)
	}
	return candidates, rows.Err()
}

// Caller holds j.mu. Supervisor and watchers belong to plugin activation.
// At most eight dedicated sockets; additional accounts retain normal polling.
func (j *accountJobs) startIdleSupervisorLocked(store *Store) {
	done := make(chan struct{})
	j.idleDone = done
	go func() {
		defer close(done)
		defer func() {
			j.mu.Lock()
			var pending []chan struct{}
			for _, watcher := range j.idleWatchers {
				watcher.cancel()
				pending = append(pending, watcher.done)
			}
			j.idleWatchers = make(map[string]*idleWatcher)
			j.mu.Unlock()
			for _, wait := range pending {
				<-wait
			}
		}()
		ticker := time.NewTicker(schedulerTick)
		defer ticker.Stop()
		for {
			select {
			case <-j.lifetime.Done():
				return
			case <-ticker.C:
			}
			candidates, err := store.idleCandidates(j.lifetime)
			if err == nil {
				j.refreshIdleWatchers(candidates)
			}
		}
	}()
}

func (j *accountJobs) refreshIdleWatchers(candidates []idleCandidate) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.lifetime.Err() != nil || j.cancel != nil {
		return
	}
	valid := make(map[string]IMAPConfig, len(candidates))
	for _, c := range candidates {
		valid[c.account] = c.config
	}
	active := 0
	now := time.Now()
	for account, watcher := range j.idleWatchers {
		config, exists := valid[account]
		if !exists || config != watcher.config {
			watcher.cancel()
			delete(j.idlePending, account)
		}
		select {
		case <-watcher.done:
			if !exists || config != watcher.config || !now.Before(watcher.retryAt) {
				delete(j.idleWatchers, account)
			}
		default:
			active++
		}
	}
	for _, c := range candidates {
		if active >= maxIdleWatchers {
			break
		}
		if j.idleWatchers[c.account] != nil {
			continue
		}
		ctx, cancel := context.WithCancel(j.lifetime)
		watcher := &idleWatcher{config: c.config, cancel: cancel, done: make(chan struct{})}
		j.idleWatchers[c.account] = watcher
		active++
		go func(c idleCandidate, w *idleWatcher) {
			defer close(w.done)
			defer w.cancel()
			secretCtx, stop := context.WithTimeout(ctx, idleSetupTimeout)
			password, err := j.credentials.Get(secretCtx, c.account)
			stop()
			if err == nil && len(password) != 0 {
				err = watchIMAPIdle(ctx, c.config, string(password), nil, func() {
					j.signalIdle(c.account, w)
				})
			} else {
				err = ErrCredentialUnavailable
			}
			delay := idleRetryDelay
			if errors.Is(err, errIdleUnsupported) {
				delay = idleUnsupportedDelay
			} else if err == nil {
				delay = schedulerTick
			}
			w.retryAt = time.Now().Add(delay)
		}(c, watcher)
	}
}
