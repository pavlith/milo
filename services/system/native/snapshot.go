package native

import (
	"context"
	"os"
	"path/filepath"
	"sync"

	"github.com/pavlith/milo/services/data"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// The renderer never chooses a filesystem path. A restore consumes the
// native selection once and only writes to a new directory.
func snapshotDialog(store *data.Service) func(context.Context, string) (*data.SnapshotInfo, error) {
	var mu sync.Mutex
	var source string
	var selected os.FileInfo
	return func(ctx context.Context, op string) (*data.SnapshotInfo, error) {
		if !mu.TryLock() {
			return nil, data.ErrConflict
		}
		defer mu.Unlock()
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		path, info := source, selected
		source, selected = "", nil
		dialogs := application.Get().Dialog
		switch op {
		case "snapshot.save":
			target, err := dialogs.SaveFile().SetFilename("milo-data.sqlite").PromptForSingleSelection()
			if err != nil || target == "" {
				return nil, err
			}
			result, err := store.Backup(ctx, target)
			return &result, err
		case "snapshot.preview":
			file, err := dialogs.OpenFile().CanChooseFiles(true).AddFilter("SQLite", "*.sqlite").PromptForSingleSelection()
			if err != nil || file == "" {
				return nil, err
			}
			stat, err := os.Lstat(file)
			if err != nil {
				return nil, err
			}
			result, err := data.PreviewSnapshot(ctx, file)
			if err != nil {
				return nil, err
			}
			source, selected = file, stat
			return &result, nil
		case "snapshot.restore":
			if path == "" || info == nil {
				return nil, data.ErrInvalid
			}
			parent, err := dialogs.OpenFile().CanChooseDirectories(true).CanChooseFiles(false).PromptForSingleSelection()
			if err != nil || parent == "" {
				return nil, err
			}
			current, err := os.Lstat(path)
			if err != nil || !os.SameFile(info, current) || current.Size() != info.Size() || !current.ModTime().Equal(info.ModTime()) {
				return nil, data.ErrConflict
			}
			result, err := data.RestoreSnapshot(ctx, path, filepath.Join(parent, "milo-restored-data"))
			return &result, err
		}
		return nil, data.ErrInvalid
	}
}
