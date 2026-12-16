//go:build !android

package main

import (
	"io/fs"

	"github.com/pavlith/milo/desktop"
)

func runMilo(assets fs.FS) error {
	return desktop.Run(assets, developmentPluginPackages())
}
