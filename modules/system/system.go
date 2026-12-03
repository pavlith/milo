// Package system composes the trusted modules shared by the native hosts.
package system

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"

	"github.com/pavlith/milo/core"
	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/modules/action"
	"github.com/pavlith/milo/modules/extensions"
	"github.com/pavlith/milo/modules/logger"
	"github.com/pavlith/milo/modules/search"
	"github.com/pavlith/milo/modules/settings"
	"github.com/pavlith/milo/modules/task"
	"github.com/pavlith/milo/services/notification"
)

const (
	ActionCatalogEvent = "milo:action-catalog-changed"
	SearchCatalogEvent = "milo:search-catalog-changed"
	TaskEvent          = "milo:task-changed"
	NotifyEvent        = "milo:notification-changed"
	LoggerEvent        = "milo:log-changed"
	SettingsEvent      = "milo:settings-changed"
)

type Modules struct {
	Manager  *lifecycle.Manager
	Logger   *logger.Service
	Settings *settings.Service
	Notify   *notification.Service
	Tasks    *task.Service
	Actions  *action.Service
	Search   *search.Service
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
	inbox := notification.New(func(change notification.Change) { dispatch(NotifyEvent, change) })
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
	return &Modules{manager, logs, preferences, inbox, tasks, actions, searches}, nil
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

func (m *Modules) ExtensionServices() extensions.Services {
	return extensions.Services{Actions: m.Actions, Search: m.Search, Logger: m.Logger,
		Notify: m.Notify, Settings: m.Settings, Tasks: m.Tasks}
}
