package desktop

import (
	"log/slog"
	"path/filepath"

	"context"
	"github.com/pavlith/milo/core"
	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/services/agent"
	"github.com/pavlith/milo/services/audio"
	"github.com/pavlith/milo/services/data"
	knowledge "github.com/pavlith/milo/services/graph"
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
	if paths.Data != "" {
		h.knowledge = knowledge.New(filepath.Join(paths.Data, "knowledge"))
		if err := h.modules.Register(h.knowledge.Definition()); err != nil {
			return nil, err
		}
	}
	if builtin.Data != nil && h.knowledge != nil {
		if err := h.modules.Register(lifecycle.Definition{ID: "data-knowledge", Stop: func(context.Context) error { return nil }, Dependencies: []string{data.ID, knowledge.ID}, Start: func(_ context.Context, scope *lifecycle.Scope) error {
			return builtin.Data.RegisterKnowledge(scope, h.knowledge)
		}}); err != nil {
			return nil, err
		}
	}
	pluginServices := builtin.PluginServices()
	pluginServices.Knowledge = h.knowledge
	pluginHost := plugins.New(paths.Data, pluginServices,
		func() { h.dispatchModuleEvent(plugins.ChangedEvent, true) })
	if h.developmentPluginPackages != "" {
		if err := pluginHost.UseDevelopmentPackages(h.developmentPluginPackages); err != nil {
			return nil, err
		}
	}
	if err := h.modules.Register(pluginHost.Definition()); err != nil {
		return nil, err
	}
	audioService := audio.New(builtin.Settings, builtin.Tasks, paths.Config, paths.Data)
	audioService.UseDevelopmentEnvironment()
	if err := h.modules.Register(audioService.Definition()); err != nil {
		return nil, err
	}
	services := append([]application.Service{application.NewService(h)}, systemnative.Services(builtin)...)
	return append(services, application.NewService(plugins.NewWorkbenchWithFileSave(pluginHost, h.savePluginFile)), application.NewService(agent.NewWorkbenchWithKnowledge(h.knowledge, paths.Config)), application.NewService(audio.NewWorkbench(audioService))), nil
}

func (h *Host) dispatchModuleEvent(name string, data any) {
	if h.window == nil || h.stopping.Load() {
		return
	}
	// The typed publishers target this window's bounded Wails event queue.
	// The app-wide emitter queues broadcasts without a capacity limit.
	h.window.DispatchWailsEvent(&application.CustomEvent{Name: name, Sender: h.window.Name(), Data: data})
}
