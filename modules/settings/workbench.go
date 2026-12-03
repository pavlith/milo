package settings

import (
	"errors"
	"slices"
)

var errInvalidTheme = errors.New("invalid mobile theme")

// Workbench exposes the trusted built-in settings editor operations.
type Workbench struct {
	settings *Service
	owners   []string
}

func NewWorkbench(service *Service, owners ...string) *Workbench {
	return &Workbench{service, append([]string{ID}, owners...)}
}

func (w *Workbench) List() (Snapshot, error) { return w.settings.List() }

func (w *Workbench) owner(id string) string {
	w.settings.mu.Lock()
	defer w.settings.mu.Unlock()
	owner := w.settings.owners[id]
	if slices.Contains(w.owners, owner) {
		return owner
	}
	return ""
}

func (w *Workbench) Set(id string, value Value) error { return w.settings.Set(w.owner(id), id, value) }
func (w *Workbench) Reset(id string) error            { return w.settings.Reset(w.owner(id), id) }
func (w *Workbench) ResetCategory(category string) error {
	return w.settings.resetCategory(category, w.owners...)
}

// ImportMobileTheme commits the legacy WebView preference at most once. A
// validated Go override wins even if it was written since the client loaded.
func (w *Workbench) ImportMobileTheme(text string) (Setting, error) {
	s := w.settings
	s.mu.Lock()
	defer s.mu.Unlock()
	legacy := Value{Text: text}
	schema := s.schemas[Theme]
	if !s.running || !valid(schema, legacy) {
		return Setting{}, errInvalidTheme
	}
	if !s.data.MobileThemeMigrated {
		next := s.copyData()
		next.MobileThemeMigrated = true
		var changed []string
		if _, overridden := next.Values[Theme]; !overridden {
			next.Values[Theme] = legacy
			changed = []string{Theme}
		}
		if err := s.commit(next, changed); err != nil {
			return Setting{}, err
		}
	}
	return s.entry(Theme), nil
}
