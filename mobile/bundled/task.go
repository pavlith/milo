package bundled

import (
	"github.com/pavlith/milo/plugins/task"
	"github.com/pavlith/milo/plugins/task/backend"
	"github.com/pavlith/milo/services/plugins"
)

func Tasks() plugins.Bundle {
	return plugins.Bundle{
		BundleInfo: plugins.BundleInfo{Platforms: []string{"android-arm64", "android-amd64"}},
		Manifest:   task.BundledManifest(),
		Locales:    task.Locales,
		Backend:    backend.Handler,
	}
}
