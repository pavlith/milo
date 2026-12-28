// Package system composes the trusted modules shared by the native hosts.
package system

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"

	"github.com/pavlith/milo/core"
	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/services/action"
	"github.com/pavlith/milo/services/data"
	"github.com/pavlith/milo/services/logger"
	"github.com/pavlith/milo/services/notify"
	"github.com/pavlith/milo/services/plugins"
	"github.com/pavlith/milo/services/search"
	"github.com/pavlith/milo/services/settings"
	"github.com/pavlith/milo/services/task"
)

const (
	ActionCatalogEvent = "milo:action-catalog-changed"
	SearchCatalogEvent = "milo:search-catalog-changed"
	TaskEvent          = "milo:task-changed"
	NotifyEvent        = "milo:notification-changed"
	LoggerEvent        = "milo:log-changed"
	DataEvent          = "milo:data-changed"
	SettingsEvent      = "milo:settings-changed"
)

type Modules struct {
	Manager  *lifecycle.Manager
	Logger   *logger.Service
	Settings *settings.Service
	Notify   *notify.Service
	Tasks    *task.Service
	Actions  *action.Service
	Search   *search.Service
	Data     *data.Service
}

func New(paths core.Paths, console *slog.Logger, dispatch func(string, any)) (*Modules, error) {
	var settingsPath string
	if paths.Config != "" {
		if !filepath.IsAbs(paths.Config) {
			return nil, errors.New("system configuration path must be absolute")
		}
		settingsPath = filepath.Join(paths.Config, "settings.json")
	}
	logs := logger.New(console.Handler(), func(change logger.Change) { dispatch(LoggerEvent, change) })
	logs.For("app").Debug("resolved application paths", "config", paths.Config, "data", paths.Data, "cache", paths.Cache)
	manager := lifecycle.NewManager(logs.For("core"))
	preferences := settings.New(settingsPath, logs.For(settings.ID),
		func(change settings.Change) { dispatch(SettingsEvent, change) })
	inbox := notify.New(func(change notify.Change) { dispatch(NotifyEvent, change) })
	tasks := task.New(logs, inbox, func(change task.Change) { dispatch(TaskEvent, change) })
	actions := action.New(logs.For(action.ID), func() { dispatch(ActionCatalogEvent, true) })
	searches := search.New(logs.For(search.ID), func() { dispatch(SearchCatalogEvent, true) })

	for _, definition := range []lifecycle.Definition{
		preferences.Definition(), inbox.Definition(), actions.Definition(), searches.Definition(),
		withRegistration(logs.Definition(preferences), action.ID, func(scope *lifecycle.Scope) error {
			return logs.RegisterActions(scope, actions)
		}),
		withRegistration(tasks.Definition(), search.ID, func(scope *lifecycle.Scope) error {
			return tasks.RegisterSearch(scope, searches)
		}),
	} {
		if err := manager.Register(definition); err != nil {
			return nil, err
		}
	}
	var catalog *data.Service
	if paths.Data != "" {
		if !filepath.IsAbs(paths.Data) {
			return nil, errors.New("system data path must be absolute")
		}
		catalog = data.New(paths.Data, func() { dispatch(DataEvent, true) })
		definition := catalog.Definition()
		definition.Dependencies = []string{settings.ID}
		if err := manager.Register(definition); err != nil {
			return nil, err
		}
	}
	return &Modules{Manager: manager, Logger: logs, Settings: preferences, Notify: inbox,
		Tasks: tasks, Actions: actions, Search: searches, Data: catalog}, nil
}

func withRegistration(definition lifecycle.Definition, dependency string, register func(*lifecycle.Scope) error) lifecycle.Definition {
	start := definition.Start
	definition.Dependencies = append(definition.Dependencies, dependency)
	definition.Start = func(ctx context.Context, scope *lifecycle.Scope) error {
		if err := start(ctx, scope); err != nil {
			return err
		}
		return register(scope)
	}
	return definition
}

func (m *Modules) PluginServices() plugins.Services {
	return plugins.Services{Actions: m.Actions, Search: m.Search, Logger: m.Logger,
		Notify: m.Notify, Settings: m.Settings, Tasks: m.Tasks, Data: m.Data}
}
