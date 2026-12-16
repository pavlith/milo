package backend

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
)

// Reconcile only positive observations of an opaque server identity.
// Missing paths and partial pages are not proof of deletion. Preserve
// a displaced bound ID so a later observation can recover a moved file.
func (y *yandexProvider) observeResources(ctx context.Context, resources []remoteResource, paths []string) (map[string]string, error) {
	err := local.Transaction(ctx, y.store.DB, func(tx *sql.Tx) error {
		for _, item := range resources {
			value, remote := item.Path, item.ResourceID
			if remote == "" || len(remote) > 1024 || !strings.HasPrefix(value, "disk:/") || value == "disk:/" ||
				(item.Type != "file" && item.Type != "dir") {
				continue
			}
			var boundID, boundPath string
			err := tx.QueryRowContext(ctx, "SELECT id,path FROM cloud_paths WHERE account=? AND remote_id=?", y.token.Account, remote).Scan(&boundID, &boundPath)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			var atID, atRemote string
			err = tx.QueryRowContext(ctx, "SELECT id,remote_id FROM cloud_paths WHERE account=? AND path=?", y.token.Account, value).Scan(&atID, &atRemote)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if boundID != "" && boundPath == value {
				continue
			}
			if boundID == "" && atID != "" && atRemote == "" {
				if _, err := tx.ExecContext(ctx, "UPDATE cloud_paths SET remote_id=? WHERE id=?", remote, atID); err != nil {
					return err
				}
				continue
			}
			if atID != "" {
				if atRemote == "" {
					if _, err := tx.ExecContext(ctx, "DELETE FROM cloud_paths WHERE id=?", atID); err != nil {
						return err
					}
				} else if _, err := tx.ExecContext(ctx, "UPDATE cloud_paths SET path=? WHERE id=?", "missing:"+atID, atID); err != nil {
					return err
				}
			}
			if boundID != "" {
				if _, err := tx.ExecContext(ctx, "UPDATE cloud_paths SET path=? WHERE id=?", value, boundID); err != nil {
					return err
				}
			} else if _, err := tx.ExecContext(ctx, "INSERT INTO cloud_paths(id,account,path,remote_id) VALUES(?,?,?,?)",
				"yd:"+randomID(), y.token.Account, value, remote); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return y.pathIDs(ctx, paths)
}

// Protect operations on previously identified items from reusing a stale
// path that now belongs to another resource. Legacy mappings are retained.
func (y *yandexProvider) verifiedPath(ctx context.Context, id string) (string, error) {
	value, err := y.resolve(ctx, id)
	if err != nil || id == cloudRoot || id == cloudTrash {
		return value, err
	}
	var remote string
	if err := y.store.QueryRowContext(ctx, "SELECT remote_id FROM cloud_paths WHERE id=? AND account=?", id, y.token.Account).Scan(&remote); err != nil {
		return "", err
	}
	if remote == "" {
		return value, nil
	}
	item, err := y.metadata(ctx, value)
	if err != nil {
		return "", err
	}
	if item.ResourceID != remote {
		return "", failure("fileChanged")
	}
	current, err := y.resolve(ctx, id)
	if err != nil || current != value {
		return "", failure("fileChanged")
	}
	return value, nil
}

// Scan a bounded window, then yield until the next tick. This is metadata
// discovery only: it never downloads content or deletes remote resources.
func (y *yandexProvider) syncFilePage(ctx context.Context, offset int) (int, error) {
	var page remotePage
	const limit = 100
	params := url.Values{"limit": {strconv.Itoa(limit)}, "offset": {strconv.Itoa(offset)}}
	if _, err := y.api(ctx, http.MethodGet, diskAPI+"/resources/files", params, &page); err != nil {
		return offset, err
	}
	var paths []string
	var observed []remoteResource
	for _, item := range page.Items {
		if item.Type == "file" && strings.HasPrefix(item.Path, "disk:/") && item.Path != "disk:/" {
			observed = append(observed, item)
			paths = append(paths, item.Path, parentPath(item.Path))
		}
	}
	if _, err := y.observeResources(ctx, observed, paths); err != nil {
		return offset, err
	}
	next := offset + len(page.Items)
	if next == offset || (page.Total != nil && next >= *page.Total) ||
		(page.Total == nil && len(page.Items) < limit) {
		return 0, nil
	}
	return next, nil
}

const syncFolderLimit = 20000
const syncFolderPage = 100

type folderScanItem struct {
	id string
	offset int
}

type folderScan struct {
	queue []folderScanItem
	seen map[string]bool
	// A capped scan is not a complete snapshot.
	capped bool
}

func newFolderScan() *folderScan {
	return &folderScan{queue: []folderScanItem{{id: cloudRoot}}, seen: map[string]bool{cloudRoot: true}}
}

func (s *folderScan) step(ctx context.Context, y *yandexProvider) (bool, error) {
	if len(s.queue) == 0 {
		return true, nil
	}
	current := s.queue[0]
	value, err := y.resolve(ctx, current.id)
	if errors.Is(err, errNotFound) {
		s.queue = s.queue[1:]
		return len(s.queue) == 0, nil
	}
	if err != nil {
		return false, err
	}
	var folder remoteResource
	params := url.Values{"path": {value}, "limit": {strconv.Itoa(syncFolderPage)}, "offset": {strconv.Itoa(current.offset)}, "sort": {"name"}}
	_, err = y.api(ctx, http.MethodGet, resourceURL(value), params, &folder)
	if errors.Is(err, errNotFound) {
		// A moved folder can be rediscovered by another parent. Do not
		// delete its identity on a missing path.
		s.queue = s.queue[1:]
		return len(s.queue) == 0, nil
	}
	if err != nil {
		return false, err
	}
	if folder.Type != "dir" || folder.Path != value {
		s.queue = s.queue[1:]
		return len(s.queue) == 0, nil
	}
	observed := []remoteResource{folder}
	paths := []string{value}
	for _, item := range folder.Embedded.Items {
		if parentPath(item.Path) != value || item.Path == value ||
			(item.Type != "file" && item.Type != "dir") {
			continue
		}
		observed = append(observed, item)
		paths = append(paths, item.Path)
	}
	ids, err := y.observeResources(ctx, observed, paths)
	if err != nil {
		return false, err
	}
	s.queue = s.queue[1:]
	if ids[value] != current.id {
		// The old folder path now belongs to another identity.
		if replacement := ids[value]; replacement != "" {
			s.add(replacement)
		}
		return len(s.queue) == 0, nil
	}
	for _, item := range observed[1:] {
		if item.Type == "dir" {
			s.add(ids[item.Path])
		}
	}
	count := len(folder.Embedded.Items)
	next := current.offset + count
	if count > 0 && ((folder.Embedded.Total != nil && next < *folder.Embedded.Total) ||
		(folder.Embedded.Total == nil && count >= syncFolderPage)) {
		s.queue = append(s.queue, folderScanItem{id: current.id, offset: next})
	}
	return len(s.queue) == 0, nil
}

func (s *folderScan) add(id string) {
	if id == "" || s.seen[id] {
		return
	}
	if len(s.seen) >= syncFolderLimit {
		s.capped = true
		return
	}
	s.seen[id] = true
	s.queue = append(s.queue, folderScanItem{id: id})
}

// Status contains only progress counters, not account identifiers or paths.
type metadataSyncStatus struct {
	State string `json:"state"`
	Pages int `json:"pages"`
	LastStep int64 `json:"lastStep,omitempty"`
	LastComplete int64 `json:"lastComplete,omitempty"`
	Capped bool `json:"capped"`
	Error string `json:"error,omitempty"`
}

func (d *desktopDrive) metadataStatus() metadataSyncStatus {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := d.syncStatus
	if out.State == "" {
		out.State = "idle"
	}
	return out
}

func (d *desktopDrive) reportMetadata(scope context.Context, update func(*metadataSyncStatus)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.accountContext == scope && !d.closed && scope.Err() == nil {
		update(&d.syncStatus)
	}
}

// Start only after a successful account status check, not at process
// startup. Account cancellation and Store.Close stop this worker.
func (d *desktopDrive) startMetadataSync(account string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed || d.syncRunning {
		return
	}
	scope := d.accountContext
	d.syncRunning = true
	d.syncStatus.State, d.syncStatus.Error = "waiting", ""
	d.live.Go(func() {
		defer func() {
			d.mu.Lock()
			if d.accountContext == scope {
				d.syncRunning = false
			}
			d.mu.Unlock()
		}()
		timer := time.NewTimer(30*time.Second)
		defer timer.Stop()
		offset := 0
		folders := newFolderScan()
		fileDone, folderDone := false, false
		for {
			select {
			case <-scope.Done():
				return
			case <-timer.C:
			}
			d.reportMetadata(scope, func(status *metadataSyncStatus) {
				if status.State == "complete" { status.Pages, status.Capped = 0, false }
				status.State, status.Error = "scanning", ""
			})
			ctx, cancel := context.WithTimeout(scope, 12*time.Second)
			y, err := d.cloud(ctx)
			if err == nil && y.token.Account != account {
				cancel()
				return
			}
			delay := 30*time.Second
			pages := 0
			if err == nil && !fileDone {
				offset, err = y.syncFilePage(ctx, offset)
				fileDone = err == nil && offset == 0
				if err == nil { pages++ }
			}
			if err == nil && !folderDone {
				folderDone, err = folders.step(ctx, y)
				if err == nil { pages++ }
			}
			cancel()
			d.reportMetadata(scope, func(status *metadataSyncStatus) {
				status.Pages += pages
				if pages > 0 { status.LastStep = time.Now().UnixMilli() }
				status.Capped = folders.capped
				status.State = "waiting"
				if err != nil {
					status.State, status.Error = "paused", reason(err)
				} else if fileDone && folderDone {
					status.State = "complete"
					if !folders.capped { status.LastComplete = time.Now().UnixMilli() }
				}
			})
			if err != nil {
				if errors.Is(err, errAuth) || errors.Is(err, errDisconnected) || errors.Is(err, errKeyring) {
					return
				}
				delay = 2*time.Minute
			} else if fileDone && folderDone {
				delay = 5*time.Minute
				offset = 0
				folders = newFolderScan()
				fileDone, folderDone = false, false
				// Keep the completed cycle visible until the next scan begins.
			}
			timer.Reset(delay)
		}
	})
}
