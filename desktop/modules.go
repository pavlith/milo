package desktop

import (
	"log/slog"

	"github.com/pavlith/milo/core"
	"github.com/pavlith/milo/desktop/linked"
	"github.com/pavlith/milo/services/agent"
	"github.com/pavlith/milo/services/audio"
	"github.com/pavlith/milo/services/data/blob"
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
	var accounts *agent.Accounts
	if paths.Data != "" {
		if paths.Config != "" {
			accounts, err = agent.NewAccounts(builtin.Data, paths.Config)
			if err != nil {
				return nil, err
			}
			if err = h.modules.Register(accounts.Definition()); err != nil {
				return nil, err
			}
		}
		h.knowledge, err = knowledge.New(builtin.Data)
		if err != nil {
			return nil, err
		}
		if err := h.modules.Register(h.knowledge.Definition()); err != nil {
			return nil, err
		}
	}
	pluginServices := builtin.PluginServices()
	pluginServices.Knowledge = h.knowledge
	if builtin.Data != nil {
		pluginServices.Linked, err = linked.Register(builtin.Data)
		if err != nil {
			return nil, err
		}
	}
	pluginHost := plugins.New(paths.Data, pluginServices,
		func() { h.dispatchModuleEvent(plugins.ChangedEvent, true) })
	if h.developmentPluginPackages != "" {
		if err := pluginHost.UseDevelopmentPackages(h.developmentPluginPackages); err != nil {
			return nil, err
		}
	}
	pluginDefinition := pluginHost.Definition()
	if accounts != nil {
		pluginDefinition.Dependencies = append(pluginDefinition.Dependencies, agent.AccountsID)
	}
	if err := h.modules.Register(pluginDefinition); err != nil {
		return nil, err
	}
	var blobs blob.Files
	if builtin.Data != nil {
		blobs = builtin.Data.Files()
	}
	audioService, err := audio.New(builtin.Settings, builtin.Tasks, paths.Config, blobs)
	if err != nil {
		return nil, err
	}
	audioService.UseDevelopmentEnvironment()
	if err := h.modules.Register(audioService.Definition()); err != nil {
		return nil, err
	}
	services := append([]application.Service{application.NewService(h)}, systemnative.Services(builtin)...)
	return append(services, application.NewService(plugins.NewWorkbenchWithFileSave(pluginHost, h.savePluginFile)), application.NewService(agent.NewWorkbenchWithKnowledge(h.knowledge, accounts)), application.NewService(audio.NewWorkbench(audioService))), nil
}

func (h *Host) dispatchModuleEvent(name string, data any) {
	if h.window == nil || h.stopping.Load() {
		return
	}
	// The typed publishers target this window's bounded Wails event queue.
	// The app-wide emitter queues broadcasts without a capacity limit.
	h.window.DispatchWailsEvent(&application.CustomEvent{Name: name, Sender: h.window.Name(), Data: data})
}
