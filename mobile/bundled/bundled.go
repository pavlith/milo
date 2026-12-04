// Package bundled defines the extensions compiled into Milo for Android.
package bundled

import (
	"io/fs"

	hello "github.com/pavlith/milo/examples/hello-world"
	helloBackend "github.com/pavlith/milo/examples/hello-world/backend"
	"github.com/pavlith/milo/plugins/contact"
	contactBackend "github.com/pavlith/milo/plugins/contact/backend"
	"github.com/pavlith/milo/plugins/drive"
	driveBackend "github.com/pavlith/milo/plugins/drive/backend"
	"github.com/pavlith/milo/plugins/task"
	taskBackend "github.com/pavlith/milo/plugins/task/backend"
	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/plugins"
)

func Extensions() []plugins.Bundle {
	return []plugins.Bundle{
		standardBundle(hello.BundledManifest(), hello.Locales, helloBackend.Handler),
		mailBundle(),
		standardBundle(contact.BundledManifest(), contact.Locales, contactBackend.Handler),
		standardBundle(drive.BundledManifest(), drive.Locales, driveBackend.Handler),
		standardBundle(task.BundledManifest(), task.Locales, taskBackend.Handler),
	}
}

func standardBundle(manifest protocol.Manifest, locales fs.FS, backend func() milo.Handler) plugins.Bundle {
	return plugins.Bundle{
		BundleInfo: plugins.BundleInfo{Platforms: []string{"android-arm64", "android-amd64"}},
		Manifest:   manifest,
		Locales:    locales,
		Backend:    backend,
	}
}
