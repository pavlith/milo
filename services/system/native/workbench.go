// Package native binds the shared system graph to Wails.
package native

import (
	"github.com/pavlith/milo/services/action"
	"github.com/pavlith/milo/services/data"
	"github.com/pavlith/milo/services/logger"
	"github.com/pavlith/milo/services/notify"
	"github.com/pavlith/milo/services/plugins"
	"github.com/pavlith/milo/services/search"
	"github.com/pavlith/milo/services/settings"
	"github.com/pavlith/milo/services/system"
	"github.com/pavlith/milo/services/task"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func init() {
	application.RegisterEvent[bool](system.DataEvent)
	application.RegisterEvent[bool](plugins.ChangedEvent)
	application.RegisterEvent[settings.Change](system.SettingsEvent)
	application.RegisterEvent[logger.Change](system.LoggerEvent)
	application.RegisterEvent[notify.Change](system.NotifyEvent)
	application.RegisterEvent[task.Change](system.TaskEvent)
	application.RegisterEvent[bool](system.ActionCatalogEvent)
	application.RegisterEvent[bool](system.SearchCatalogEvent)
}

func Services(m *system.Modules) []application.Service {
	return []application.Service{
		application.NewService(data.NewWorkbenchWithSnapshots(m.Data, snapshotDialog(m.Data))),
		application.NewService(settings.NewWorkbench(m.Settings, logger.ID)),
		application.NewService(logger.NewWorkbench(m.Logger)),
		application.NewService(notify.NewWorkbench(m.Notify)),
		application.NewService(task.NewWorkbench(m.Tasks)),
		application.NewService(action.NewWorkbench(m.Actions)),
		application.NewService(search.NewWorkbench(m.Search)),
	}
}
