package hello

import (
	"embed"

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
	manifest.Contributes.Menus = nil
	manifest.Contributes.StatusItems = nil
	return manifest
}
