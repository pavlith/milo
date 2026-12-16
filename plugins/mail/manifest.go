package mail

import (
	"embed"
	"slices"

	"github.com/pavlith/milo/sdk/go/protocol"
)

//go:embed manifest.json
var manifestJSON []byte

//go:embed locale/*.json
var Locales embed.FS

// BundledManifest reuses the same actions and surfaces with APK-owned entrypoints.
func BundledManifest() protocol.Manifest {
	var manifest protocol.Manifest
	if err := protocol.Decode(manifestJSON, &manifest); err != nil {
		panic(err)
	}
	manifest.Entrypoints = protocol.EntryPoints{}
	manifest.Contributes.Activities = nil
	manifest.Contributes.Views = nil
	// No desktop view remains to own sidebar actions.
	manifest.Contributes.SidebarActions = nil
	manifest.Contributes.StatusItems = nil
	// Android selects folders inside the primary Mail destination.
	inbox := manifest.ID + ".inbox"
	manifest.Contributes.Editors = slices.DeleteFunc(manifest.Contributes.Editors, func(item protocol.Editor) bool {
		return item.ID == inbox
	})
	manifest.Contributes.Actions = slices.DeleteFunc(manifest.Contributes.Actions, func(item protocol.Action) bool {
		return item.Editor == inbox
	})
	return manifest
}
