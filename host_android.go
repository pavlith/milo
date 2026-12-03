//go:build android

package main

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/pavlith/milo/core/module"
	"github.com/pavlith/milo/mobile"
	"github.com/pavlith/milo/modules/system"
	systemnative "github.com/pavlith/milo/modules/system/native"
	"github.com/wailsapp/wails/v3/pkg/application"
)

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

	// Wails nativeInit installs its JNI bridge before invoking the Go entry point.
	paths, err := mobile.PrivatePaths(application.Mobile.StoragePath())
	if err != nil {
		return err
	}
	var window *application.WebviewWindow
	host := &AndroidModules{}
	publish := func(name string, data any) {
		if window != nil && !host.stopping.Load() {
			window.DispatchWailsEvent(&application.CustomEvent{Name: name, Sender: window.Name(), Data: data})
		}
	}
	modules, err := system.New(paths, slog.Default(), publish)
	if err != nil {
		return err
	}
	host.manager = modules.Manager
	diagnostics := mobile.NewService(product.Version, application.Mobile.StoragePath, func(nonce string) {
		publish("milo:mobile-probe", nonce)
	})
	services := append([]application.Service{application.NewService(host)}, systemnative.Services(modules)...)
	services = append(services, application.NewService(diagnostics))
	native := application.New(application.Options{
		Name:        "Milo",
		Description: "Milo Mobile Workbench",
		Android:     application.AndroidOptions{},
		Services:    services,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})
	window = native.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:  "workbench",
		Title: "Milo",
		URL:   "/",
	})
	return native.Run()
}

// Wails runs the first service's startup hook before exposing the WebView.
type AndroidModules struct {
	manager  *module.Manager
	stopping atomic.Bool
}

func (h *AndroidModules) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	return h.manager.Start(ctx)
}

func (h *AndroidModules) ServiceShutdown() error {
	h.stopping.Store(true)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return h.manager.Shutdown(ctx)
}
