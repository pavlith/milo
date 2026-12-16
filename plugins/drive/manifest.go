package drive

import (
	"embed"
	"slices"

	"github.com/pavlith/milo/sdk/go/protocol"
)

//go:embed manifest.json
var manifestJSON []byte

//go:embed locale/*.json
var Locales embed.FS

func BundledManifest() protocol.Manifest {
	var manifest protocol.Manifest
	if err := protocol.Decode(manifestJSON, &manifest); err != nil {
		panic(err)
	}
	manifest.Entrypoints = protocol.EntryPoints{}
	manifest.Contributes.Activities = nil
	manifest.Contributes.Views = nil
	manifest.Contributes.Panels = nil
	manifest.Contributes.SettingsPages = nil
	manifest.Contributes.Actions = slices.DeleteFunc(manifest.Contributes.Actions, func(action protocol.Action) bool {
		return action.ID == "pavlith.drive.upload-dialog"
	})
	manifest.Contributes.Dialogs = slices.DeleteFunc(manifest.Contributes.Dialogs, func(dialog protocol.Dialog) bool {
		return dialog.ID == "pavlith.drive.upload-picker"
	})
	manifest.Contributes.SidebarActions = manifest.Contributes.SidebarActions[:1]
	manifest.Contributes.SidebarActions[0].Target = "pavlith.drive.activity"
	return manifest
}
