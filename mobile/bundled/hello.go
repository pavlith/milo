// Package bundled defines the extensions compiled into Milo for Android.
package bundled

import (
	hello "github.com/pavlith/milo/extensions/examples/hello-world"
	"github.com/pavlith/milo/extensions/examples/hello-world/backend"
	"github.com/pavlith/milo/services/plugins"
)

func HelloWorld() plugins.Bundle {
	return plugins.Bundle{
		BundleInfo: plugins.BundleInfo{Platforms: []string{"android-arm64", "android-amd64"}},
		Manifest:   hello.BundledManifest(),
		Locales:    hello.Locales,
		Backend:    backend.Handler,
	}
}
