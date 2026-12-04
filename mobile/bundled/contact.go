package bundled

import (
	"github.com/pavlith/milo/plugins/contact"
	"github.com/pavlith/milo/plugins/contact/backend"
	"github.com/pavlith/milo/services/plugins"
)

func Contacts() plugins.Bundle {
	return plugins.Bundle{
		BundleInfo: plugins.BundleInfo{Platforms: []string{"android-arm64", "android-amd64"}},
		Manifest:   contact.BundledManifest(),
		Locales:    contact.Locales,
		Backend:    backend.Handler,
	}
}
