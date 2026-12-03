//go:build android

package main

import (
	"encoding/json"
	"errors"
	"io/fs"

	"github.com/pavlith/milo/mobile"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// M01 intentionally does not start the desktop module or extension host.
func runMilo(assets fs.FS) error {
	var product struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(productMetadata, &product); err != nil {
		return err
	}
	if product.Version == "" {
		return errors.New("Milo version metadata is empty")
	}

	var native *application.App
	service := mobile.NewService(product.Version, application.Mobile.StoragePath, func(nonce string) {
		native.Event.Emit("milo:mobile-probe", nonce)
	})
	native = application.New(application.Options{
		Name:        "Milo",
		Description: "Milo Mobile Foundation",
		Android:     application.AndroidOptions{},
		Services:    []application.Service{application.NewService(service)},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})
	native.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Milo",
		URL:   "/",
	})
	return native.Run()
}
