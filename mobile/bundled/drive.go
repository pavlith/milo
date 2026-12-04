package bundled

import (
	"github.com/pavlith/milo/plugins/drive"
	"github.com/pavlith/milo/plugins/drive/backend"
	"github.com/pavlith/milo/services/plugins"
)

func Drive() plugins.Bundle {
	return plugins.Bundle{
		BundleInfo: plugins.BundleInfo{Platforms: []string{"android-arm64", "android-amd64"}},
		Manifest:   drive.BundledManifest(),
		Locales:    drive.Locales,
		Backend:    backend.Handler,
	}
}
