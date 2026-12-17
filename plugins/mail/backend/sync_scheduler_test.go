package backend

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

func TestSchedulerTargetsAndCheckpointPriority(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.SeedDemo(ctx); err != nil {
		t.Fatal(err)
	}
	account, err := store.AddIMAPAccount(ctx, IMAPConfig{Address: "test@example.invalid", Host: "mail.example.invalid", Username: "test", Port: 993})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	targets, err := store.dueSyncTargets(ctx, now)
	if err != nil || !slices.Equal(targets, []syncTarget{{account: account}}) {
		t.Fatalf("new account: %+v %v", targets, err)
	}
	state := folderSyncCheckpoint{nextUID: 11, uidNext: 11, historyBeforeUID: 1}
	if err := store.saveInbox(ctx, account, inboxSnapshot{uidValidity: 42, checkpoint: &state, folders: []remoteFolder{{name: inboxName}, {name: "Archive"}}}); err != nil {
		t.Fatal(err)
	}
	archive := remoteFolderID(account, "Archive")
	targets, err = store.dueSyncTargets(ctx, time.Now())
	if err != nil || !slices.Equal(targets, []syncTarget{{account: account, folder: archive}}) {
		t.Fatalf("new folder priority: %+v %v", targets, err)
	}
	if err := store.saveMailbox(ctx, account, "Archive", inboxSnapshot{uidValidity: 43, checkpoint: &state}); err != nil {
		t.Fatal(err)
	}
	finished := time.Now()
	targets, err = store.dueSyncTargets(ctx, finished)
	if err != nil || len(targets) != 0 {
		t.Fatalf("complete folders synced too soon: %+v %v", targets, err)
	}
	if _, err := store.db.ExecContext(ctx, "UPDATE folder_sync_state SET history_before_uid=10 WHERE folder_id=?", archive); err != nil {
		t.Fatal(err)
	}
	targets, err = store.dueSyncTargets(ctx, finished.Add(schedulerTick))
	if err != nil || !slices.Equal(targets, []syncTarget{{account: account, folder: archive}}) {
		t.Fatalf("history not resumed: %+v %v", targets, err)
	}
	targets, err = store.dueSyncTargets(ctx, finished.Add(folderSyncInterval))
	if err != nil || len(targets) != 2 {
		t.Fatalf("periodic refresh: %+v %v", targets, err)
	}
}

func TestForegroundPreemptsBackground(t *testing.T) {
	j := newAccountJobs(nil)
	defer j.shutdown(context.Background())
	entered, released, completed := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(completed)
		j.runBackground(syncTarget{account: "a"}, func(ctx context.Context) error {
			close(entered)
			<-ctx.Done()
			close(released)
			return ctx.Err()
		})
	}()
	<-entered
	manual := make(chan error, 1)
	if err := j.start("manual", "sync", "a", func(ctx context.Context) (string, error) {
		select {
		case <-released:
			manual <- nil
		default:
			manual <- errors.New("foreground ran before background lease released")
		}
		return "folder", nil
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-manual:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("foreground blocked")
	}
	<-completed
	j.mu.Lock()
	done := j.done
	j.mu.Unlock()
	<-done
	status := j.snapshot()
	if status.ID != "manual" || status.State != "done" || status.Background == nil || status.Background.State != "cancelled" || status.Revision != 1 {
		t.Fatalf("foreground status lost: %+v", status)
	}
	if started, err := j.runBackground(syncTarget{account: "a"}, func(context.Context) error { return nil }); !started || err != nil {
		t.Fatalf("background failed to resume: %v %v", started, err)
	}
	status = j.snapshot()
	if status.ID != "manual" || status.Revision != 2 {
		t.Fatalf("background clobbered job: %+v", status)
	}
}

func TestSchedulerActivationShutdown(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	j := newAccountJobs(&jobCredentials{values: make(map[string]string)})
	j.startScheduler(store)
	j.mu.Lock()
	done := j.schedulerDone
	j.mu.Unlock()
	if done == nil {
		t.Fatal("scheduler did not start")
	}
	j.shutdown(ctx)
	select {
	case <-done:
	default:
		t.Fatal("scheduler survived shutdown")
	}
}
