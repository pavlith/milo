package mobile

import (
	"errors"
	"path/filepath"

	"github.com/pavlith/milo/core"
)

// PrivatePaths partitions Wails Mobile.StoragePath (Android Context.getFilesDir).
// The pinned bridge exposes only the files directory. Cache has its own private
// subdirectory, with no expectation of Android cache eviction.
func PrivatePaths(root string) (core.Paths, error) {
	if !filepath.IsAbs(root) || filepath.Clean(root) == string(filepath.Separator) {
		return core.Paths{}, errors.New("Android app-private storage is unavailable")
	}
	base := filepath.Join(root, "milo")
	return core.Paths{
		Config: filepath.Join(base, "config"),
		Data:   filepath.Join(base, "data"),
		Cache:  filepath.Join(base, "cache"),
	}, nil
}
