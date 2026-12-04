package desktop

import (
	"log/slog"

	"github.com/pavlith/milo/core"
	"github.com/pavlith/milo/services/plugins"
	"github.com/pavlith/milo/services/system"
	systemnative "github.com/pavlith/milo/services/system/native"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func (h *Host) configureModules(paths core.Paths, console *slog.Logger) ([]application.Service, error) {
	builtin, err := system.New(paths, console, h.dispatchModuleEvent)
	if err != nil {
		return nil, err
	}
	h.modules = builtin.Manager
	h.logger = builtin.Logger.For("app")
	extensionHost := plugins.New(paths.Data, builtin.ExtensionServices(),
		func() { h.dispatchModuleEvent(plugins.ChangedEvent, true) })
	if err := h.modules.Register(extensionHost.Definition()); err != nil {
		return nil, err
	}
	services := append([]application.Service{application.NewService(h)}, systemnative.Services(builtin)...)
	return append(services, application.NewService(plugins.NewWorkbenchWithDriveExport(extensionHost, h.saveDriveFile))), nil
}

func (h *Host) dispatchModuleEvent(name string, data any) {
	if h.window == nil || h.stopping.Load() {
		return
	}
	// The typed publishers target this window's bounded Wails event queue.
	// The app-wide emitter queues broadcasts without a capacity limit.
	h.window.DispatchWailsEvent(&application.CustomEvent{Name: name, Sender: h.window.Name(), Data: data})
}
