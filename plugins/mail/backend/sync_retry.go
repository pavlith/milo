package backend

import (
	"context"
	"errors"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
)

const (
	syncRetryBase = 15 * time.Second
	syncRetryMax = 15 * time.Minute
	credentialRetryBase = time.Minute
	idleUnsupportedRetry = 10 * time.Minute
)

var errIMAPTLSVerification = errors.New("IMAP server certificate verification failed")

type syncRetryKey struct {
	account, folder string
	idle bool
}

type syncRetryState struct {
	attempts int
	retryAt time.Time
	permanent bool
	errorKey string
	unsupported bool
}

type syncFailure struct {
	FolderID string `json:"folderId,omitempty"`
	Channel string `json:"channel"`
	State string `json:"state"`
	ErrorKey string `json:"errorKey,omitempty"`
	Attempts int `json:"attempts"`
	RetryAt int64 `json:"retryAt,omitempty"`
}

type accountSyncHealth struct {
	AccountID string `json:"accountId"`
	LastSuccess int64 `json:"lastSuccess,omitempty"`
	IdleState string `json:"idleState"`
	Failures []syncFailure `json:"failures,omitempty"`
}

// Capped exponential delay with 50–100% jitter; bounded even after years
// of retries or a long suspend. The random sample is injectable for tests.
func retryDelay(base time.Duration, attempts int, sample float64) time.Duration {
	delay := base
	for n := 1; n < attempts && delay < syncRetryMax; n++ {
		delay = min(delay*2, syncRetryMax)
	}
	sample = max(0, min(1, sample))
	return delay/2 + time.Duration(float64(delay/2)*sample)
}

func (j *accountJobs) retryAllowed(key syncRetryKey, now time.Time) bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.retryAllowedLocked(key, now)
}

func (j *accountJobs) retryAllowedLocked(key syncRetryKey, now time.Time) bool {
	return !j.blockedAccounts[key.account].permanent && !now.Before(j.retries[key].retryAt)
}

func (j *accountJobs) resetAccountRetryLocked(account string) {
	delete(j.blockedAccounts, account)
	for key := range j.retries {
		if key.account == account {
			delete(j.retries, key)
		}
	}
}

// Manual sync always bypasses automatic cooldown. A successful explicit sync
// proves that the current credentials/TLS work; a cancelled one proves nothing.
func (j *accountJobs) recordManualSync(ctx context.Context, account, folder string, err error) {
	if err != nil && ctx.Err() != nil {
		err = ctx.Err()
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	j.recordRetryLocked(syncRetryKey{account: account, folder: folder}, err, time.Now(), true)
}

// Caller holds j.mu. Only safe read-only sync/IDLE work participates. Never
// automatically retry SMTP DATA, STORE or MOVE through this policy.
func (j *accountJobs) recordRetryLocked(key syncRetryKey, err error, now time.Time, manual bool) {
	if key.account == "" || errors.Is(err, context.Canceled) || errors.Is(err, ErrIMAPSyncRunning) {
		return
	}
	if err == nil {
		if manual {
			j.resetAccountRetryLocked(key.account)
		}
		delete(j.retries, key)
		if !key.idle {
			j.syncSuccess[key.account] = now.Unix()
		}
		return
	}
	previous := j.retries[key]
	state := syncRetryState{attempts: min(previous.attempts+1, 1000)}
	_, state.errorKey = accountJobError(err)
	if errors.Is(err, ErrIMAPLogin) || errors.Is(err, errIMAPTLSVerification) || errors.Is(err,ErrOAuthReconnect) || errors.Is(err,ErrOAuthUnsupported) || errors.Is(err,ErrOAuthProtected) {
		state.permanent = true
		if errors.Is(err, errIMAPTLSVerification) {
			state.errorKey = "tlsFailed"
		}
		j.blockedAccounts[key.account] = state
		if watcher := j.idleWatchers[key.account]; watcher != nil {
			watcher.retired = true
			watcher.cancel()
		}
		return
	}
	if errors.Is(err, errIdleUnsupported) {
		state.unsupported = true
		state.attempts = 0
		state.errorKey = ""
		state.retryAt = now.Add(idleUnsupportedRetry)
	} else {
		base := syncRetryBase
		if errors.Is(err, ErrCredentialUnavailable) {
			base = credentialRetryBase
		}
		if errors.Is(err, context.DeadlineExceeded) {
			state.errorKey = "timedOut"
		}
		state.retryAt = now.Add(retryDelay(base, state.attempts, rand.Float64()))
	}
	j.retries[key] = state
}

// Return an immutable, deterministic snapshot using sanitized error keys only.
func (j *accountJobs) healthSnapshotLocked() []accountSyncHealth {
	accounts := make(map[string]*accountSyncHealth)
	get := func(id string) *accountSyncHealth {
		if accounts[id] == nil {
			accounts[id] = &accountSyncHealth{AccountID: id, LastSuccess: j.syncSuccess[id], IdleState: "polling"}
		}
		return accounts[id]
	}
	for account := range j.syncSuccess {
		get(account)
	}
	for account, watcher := range j.idleWatchers {
		health := get(account)
		if watcher.connected && !watcher.retired {
			health.IdleState = "connected"
		}
	}
	for account, state := range j.blockedAccounts {
		health := get(account)
		health.IdleState = "blocked"
		health.Failures = append(health.Failures, syncFailure{Channel: "account", State: "blocked", ErrorKey: state.errorKey, Attempts: state.attempts})
	}
	for key, state := range j.retries {
		health := get(key.account)
		if j.blockedAccounts[key.account].permanent {
			continue
		}
		channel, status := "sync", "retrying"
		if key.idle {
			channel = "idle"
			if state.unsupported {
				status = "polling"
			} else {
				health.IdleState = "retrying"
			}
		}
		health.Failures = append(health.Failures, syncFailure{FolderID: key.folder, Channel: channel, State: status, ErrorKey: state.errorKey, Attempts: state.attempts, RetryAt: state.retryAt.Unix()})
	}
	result := make([]accountSyncHealth, 0, len(accounts))
	for _, health := range accounts {
		slices.SortFunc(health.Failures, func(a, b syncFailure) int {
			if c := strings.Compare(a.Channel, b.Channel); c != 0 {
				return c
			}
			return strings.Compare(a.FolderID, b.FolderID)
		})
		result = append(result, *health)
	}
	slices.SortFunc(result, func(a, b accountSyncHealth) int { return strings.Compare(a.AccountID, b.AccountID) })
	return result
}
