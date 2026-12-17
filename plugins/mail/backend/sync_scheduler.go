package backend

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

const (
	schedulerTick = 5 * time.Second
	inboxSyncInterval = time.Minute
	folderSyncInterval = 5 * time.Minute
	backgroundFailureDelay = time.Minute
)

type syncTarget struct {
	account string
	folder string // empty means account catalog + INBOX
}

type backgroundSyncStatus struct {
	AccountID string `json:"accountId"`
	FolderID string `json:"folderId,omitempty"`
	State string `json:"state"`
	ErrorKey string `json:"errorKey,omitempty"`
}

// Schedule all configured accounts, never the demo account. An account's
// catalog is refreshed through INBOX; the remaining folders are independent
// targets. Pending forward/history checkpoints become eligible after a
// short interval. Oldest successful sync first gives accounts and folders
// a fair turn instead of monopolizing the worker with one large mailbox.
func (s *Store) dueSyncTargets(ctx context.Context, now time.Time) ([]syncTarget, error) {
	rows, err := s.db.QueryContext(ctx, `WITH targets AS (
		SELECT a.account_id AS account, '' AS folder,
			a.last_sync AS last_sync,
			CASE WHEN a.reset_inbox=1 OR st.folder_id IS NULL THEN 1
				WHEN st.next_uid<st.uid_next OR st.history_before_uid>1 THEN 1 ELSE 0 END AS pending,
			? AS regular_interval
		FROM imap_accounts a
		LEFT JOIN folders f ON f.account_id=a.account_id AND f.name='INBOX'
		LEFT JOIN folder_sync_state st ON st.folder_id=f.id AND st.uid_validity=f.uid_validity
		UNION ALL
		SELECT a.account_id,f.id,COALESCE(st.last_sync_at,0),
			CASE WHEN st.folder_id IS NULL OR st.next_uid<st.uid_next OR st.history_before_uid>1
				THEN 1 ELSE 0 END,
			?
		FROM imap_accounts a JOIN folders f ON f.account_id=a.account_id AND f.name<>'INBOX'
		LEFT JOIN folder_sync_state st ON st.folder_id=f.id AND st.uid_validity=f.uid_validity
		WHERE a.reset_inbox=0
	)
	SELECT account,folder FROM targets
	WHERE last_sync=0 OR last_sync <= ? - CASE WHEN pending=1 THEN ? ELSE regular_interval END
	ORDER BY last_sync ASC, account ASC, folder ASC`,
		int64(inboxSyncInterval/time.Second), int64(folderSyncInterval/time.Second),
		now.Unix(), int64(schedulerTick/time.Second))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var targets []syncTarget
	for rows.Next() {
		var target syncTarget
		if err := rows.Scan(&target.account, &target.folder); err != nil {
			return nil, err
		}
		targets = append(targets, target)
	}
	return targets, rows.Err()
}

func (j *accountJobs) startScheduler(store *Store) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.credentials == nil || j.lifetime.Err() != nil || j.schedulerDone != nil {
		return
	}
	done := make(chan struct{})
	j.schedulerDone = done
	j.startIdleSupervisorLocked(store)
	go func() {
		defer close(done)
		ticker := time.NewTicker(schedulerTick)
		defer ticker.Stop()
		// In-memory account cooldown avoids a failing server or locked
		// credential store monopolizing all subsequent scheduler ticks.
		cooldown := make(map[string]time.Time)
		for {
			select {
			case <-j.lifetime.Done():
				return
			case <-ticker.C:
			case <-j.idleWake:
			}
			now := time.Now()
			for account, until := range cooldown {
				if !now.Before(until) {
					delete(cooldown, account)
				}
			}
			targets, err := store.dueSyncTargets(j.lifetime, now)
			if err != nil {
				continue
			}
			pending := j.pendingIdle()
			// Push INBOX events ahead of ordinary due work. Preserve events
			// received during a sync until a subsequent successful cycle.
			accounts := make([]string, 0, len(pending))
			for account := range pending {
				accounts = append(accounts, account)
			}
			slices.SortFunc(accounts, strings.Compare)
			urgent := make([]syncTarget, 0, len(accounts))
			for _, account := range accounts {
				urgent = append(urgent, syncTarget{account: account})
			}
			targets = append(urgent, targets...)
			for _, target := range targets {
				if _, blocked := cooldown[target.account]; blocked {
					continue
				}
				started, err := j.runBackground(target, func(ctx context.Context) error {
					return store.syncMailbox(ctx, target.account, target.folder, j.credentials, nil)
				})
				if started && err == nil && target.folder == "" {
					j.ackIdle(target.account, pending[target.account])
				}
				if started && err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, ErrIMAPSyncRunning) {
					cooldown[target.account] = time.Now().Add(backgroundFailureDelay)
				}
				// Exactly one bounded sync per tick. A foreground action
				// reserving the job slot prevents any new background lease.
				break
			}
		}
	}()
}

// Background work deliberately does not replace the foreground job status.
// Existing UI observes the same revision counter and can refresh after each
// successful transaction without treating automatic work as a manual action.
func (j *accountJobs) runBackground(target syncTarget, run func(context.Context) error) (bool, error) {
	j.mu.Lock()
	if j.lifetime.Err() != nil || j.cancel != nil || j.backgroundCancel != nil {
		j.mu.Unlock()
		return false, nil
	}
	ctx, cancel := context.WithTimeout(j.lifetime, 35*time.Second)
	done := make(chan struct{})
	j.backgroundCancel = cancel
	j.backgroundDone = done
	j.backgroundStatus = &backgroundSyncStatus{AccountID: target.account, FolderID: target.folder, State: "running"}
	j.mu.Unlock()

	err := run(ctx)
	state, key := "done", ""
	if err != nil {
		state = "failed"
		_, key = accountJobError(err)
		if errors.Is(ctx.Err(), context.Canceled) {
			state, key = "cancelled", ""
			err = context.Canceled
		} else if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
			key = "timedOut"
		}
	}
	cancel()
	j.mu.Lock()
	j.backgroundStatus = &backgroundSyncStatus{AccountID: target.account, FolderID: target.folder, State: state, ErrorKey: key}
	if err == nil {
		j.revision++
	}
	j.backgroundCancel = nil
	j.backgroundDone = nil
	close(done)
	j.mu.Unlock()
	return true, err
}
