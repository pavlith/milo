package calendar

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
	var m protocol.Manifest
	if err := protocol.Decode(manifestJSON, &m); err != nil { panic(err) }
	m.Entrypoints = protocol.EntryPoints{}
	m.Contributes.Activities = nil
	m.Contributes.Views = nil
	m.Contributes.Editors = nil
	m.Contributes.Actions = slices.DeleteFunc(m.Contributes.Actions, func(a protocol.Action) bool { return a.Editor != "" })
	// The desktop reference opener requires the agenda editor.
	m.Capabilities.Provides = nil
	m.Permissions = slices.DeleteFunc(m.Permissions, func(grant string) bool { return grant == "integration.provide" })
	return m
}
