// Package bundled defines the plugins compiled into Milo for Android.
package bundled

import (
	"io/fs"

	"github.com/pavlith/milo/plugins/calendar"
	calendarBackend "github.com/pavlith/milo/plugins/calendar/backend"
	"github.com/pavlith/milo/plugins/contact"
	contactBackend "github.com/pavlith/milo/plugins/contact/backend"
	"github.com/pavlith/milo/plugins/drive"
	driveBackend "github.com/pavlith/milo/plugins/drive/backend"
	"github.com/pavlith/milo/plugins/project"
	taskBackend "github.com/pavlith/milo/plugins/project/backend"
	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/plugins"
)

func Plugins() []plugins.Bundle {
	return []plugins.Bundle{
		mailBundle(),
		standardBundle(calendar.BundledManifest(), calendar.Locales, calendarBackend.Handler),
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
