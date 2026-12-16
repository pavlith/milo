package contact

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
	manifest.Contributes.Dialogs = nil
	manifest.Contributes.SidebarActions = nil
	manifest.Contributes.Editors = slices.DeleteFunc(manifest.Contributes.Editors, func(item protocol.Editor) bool {
		return item.ID == manifest.ID+".browser"
	})
	// Desktop opens a resource dialog; bundled mobile keeps its existing editor.
	for i := range manifest.Contributes.Actions {
		action := &manifest.Contributes.Actions[i]
		if action.ID == manifest.ID+".open" {
			action.Dialog = ""
			action.Editor = manifest.ID + ".editor"
		}
	}
	manifest.Contributes.Actions = slices.DeleteFunc(manifest.Contributes.Actions, func(item protocol.Action) bool {
		return item.Editor == manifest.ID+".browser" || item.Dialog != "" || item.ID == manifest.ID+".stage-avatar"
	})
	return manifest
}
