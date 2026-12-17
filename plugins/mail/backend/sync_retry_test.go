package backend

import (
	"context"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
)

func TestRetryDelayBounded(t *testing.T) {
	if got := retryDelay(syncRetryBase, 1, 0); got != syncRetryBase/2 {
		t.Fatalf("first jitter: %v", got)
	}
	if got := retryDelay(syncRetryBase, 3, 1); got != 4*syncRetryBase {
		t.Fatalf("exponential delay: %v", got)
	}
	if got := retryDelay(syncRetryBase, 1000000, 1); got != syncRetryMax {
		t.Fatalf("cap: %v", got)
	}
}

func TestLoginFailureClassification(t *testing.T) {
	for _, tc := range []struct{code imap.ResponseCode; want error}{
		{imap.ResponseCodeAuthenticationFailed, ErrIMAPLogin},
		{imap.ResponseCodeUnavailable, ErrIMAPConnection},
		{imap.ResponseCodeServerBug, ErrIMAPConnection},
		{"", ErrIMAPLogin},
	} {
		got := classifyLoginFailure(&imap.Error{Type: imap.StatusResponseTypeNo, Code: tc.code, Text: "private server text"})
		if got != tc.want {
			t.Fatalf("code %s: %v", tc.code, got)
		}
	}
}

func TestRetryIsolationAndManualRecovery(t *testing.T) {
	j := newAccountJobs(nil)
	defer j.shutdown(context.Background())
	now := time.Now()
	a := syncRetryKey{account: "a", folder: "archive"}
	inbox := syncRetryKey{account: "a"}
	idle := syncRetryKey{account: "a", idle: true}
	other := syncRetryKey{account: "b"}
	j.recordRetryLocked(a, ErrIMAPConnection, now, false)
	if j.retryAllowedLocked(a, now) || !j.retryAllowedLocked(inbox, now) ||
		!j.retryAllowedLocked(idle, now) || !j.retryAllowedLocked(other, now) {
		t.Fatal("folder failure blocked unrelated work")
	}
	at := j.retries[a].retryAt
	if !j.retryAllowedLocked(a, at) {
		t.Fatal("retry never became due")
	}
	j.recordRetryLocked(a, context.Canceled, now, false)
	if j.retries[a].attempts != 1 {
		t.Fatal("foreground preemption counted as failure")
	}
	j.recordRetryLocked(idle, ErrIMAPLogin, now, false)
	if j.retryAllowedLocked(a, now.Add(24*time.Hour)) ||
		j.retryAllowedLocked(inbox, now) || j.retryAllowedLocked(idle, now) || !j.retryAllowedLocked(other, now) {
		t.Fatal("authentication block not shared per account")
	}
	health := j.healthSnapshotLocked()
	if len(health) != 1 || health[0].IdleState != "blocked" || health[0].Failures[0].ErrorKey != "loginFailed" {
		t.Fatalf("health: %+v", health)
	}
	j.recordManualSync(context.Background(), "a", "", nil)
	if !j.retryAllowedLocked(a, now) || !j.retryAllowedLocked(idle, now) {
		t.Fatal("manual recovery failed to clear retries")
	}
	j.recordRetryLocked(idle, errIdleUnsupported, now, false)
	if j.retryAllowedLocked(idle, now) || !j.retryAllowedLocked(inbox, now) {
		t.Fatal("unsupported IDLE blocked polling")
	}
	j.recordRetryLocked(inbox, errIMAPTLSVerification, now, false)
	if j.retryAllowedLocked(idle, now) {
		t.Fatal("certificate failure did not block automatic login")
	}
	j.resetAccountRetryLocked("a")
	if !j.retryAllowedLocked(idle, now) {
		t.Fatal("settings reset did not unblock")
	}
}
