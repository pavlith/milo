//go:build !android

package main

import (
	"io/fs"

	"github.com/pavlith/milo/app"
)

func runMilo(assets fs.FS) error {
	return app.Run(assets)
}
