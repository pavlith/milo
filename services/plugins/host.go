// Package plugins manages explicitly trusted, locally installed plugins.
package plugins

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"

	"github.com/pavlith/milo/services/action"
	"github.com/pavlith/milo/services/data"
	knowledge "github.com/pavlith/milo/services/graph"
	"github.com/pavlith/milo/services/logger"
	"github.com/pavlith/milo/services/notify"
	"github.com/pavlith/milo/services/search"
	"github.com/pavlith/milo/services/settings"
	"github.com/pavlith/milo/services/task"
)

const (
	ID           = "plugins"
	ChangedEvent = "milo:plugins-changed"
)

type Services struct {
	Actions   *action.Service
	Search    *search.Service
	Logger    *logger.Service
	Notify    *notify.Service
	Settings  *settings.Service
	Tasks     *task.Service
	Knowledge *knowledge.Service
	Data      *data.Service
	Linked    map[string]LinkedBackend
}

type Package struct {
	ID           string                `json:"id"`
	Manifest     protocol.Manifest     `json:"manifest"`
	Dictionaries protocol.Dictionaries `json:"dictionaries,omitempty"`
	State        string                `json:"state"`
	Diagnostic   string                `json:"diagnostic,omitempty"`
	Bundle       *BundleInfo           `json:"bundle,omitempty"`
}

type Activation struct {
	Manifest     protocol.Manifest     `json:"manifest"`
	Dictionaries protocol.Dictionaries `json:"dictionaries,omitempty"`
	Session      string                `json:"session"`
}

type session struct {
	Activation
	dir     string
	backend backend
	scope   lifecycle.Scope
	tasks   *task.Owner
	op      sync.Mutex
	active  atomic.Bool
	ready   atomic.Bool
	ctx     context.Context
	cancel  context.CancelFunc
	timer   *time.Timer
}

type Host struct {
	packages            string
	data                string
	services            Services
	changed             func()
	platform            string
	bundles             map[string]Bundle
	developmentPackages map[string]string

	mu       sync.Mutex
	ctx      context.Context
	sessions map[string]*session
	failures map[string]string
}

func New(data string, services Services, changed func()) *Host {
	base := filepath.Join(data, "plugins")
	return &Host{packages: filepath.Join(base, "packages"), data: filepath.Join(base, "data"),
		services: services, changed: changed, platform: currentPlatform(), sessions: make(map[string]*session), failures: make(map[string]string)}
}

func (h *Host) Definition() lifecycle.Definition {
	dependencies := []string{action.ID, search.ID, logger.ID, notify.ID, settings.ID, task.ID}
	if h.services.Data != nil {
		dependencies = append(dependencies, data.ID)
	}
	if h.services.Knowledge != nil {
		dependencies = append(dependencies, knowledge.ID)
	}
	return lifecycle.Definition{
		ID: ID, Dependencies: dependencies,
		Start: func(ctx context.Context, _ *lifecycle.Scope) error {
			h.mu.Lock()
			h.ctx = ctx
			h.mu.Unlock()
			return h.activateDevelopmentPackages(ctx)
		},
		Stop: h.stop,
	}
}

func (h *Host) publish() {
	if h.changed != nil {
		h.changed()
	}
}

func (h *Host) load(id string) (protocol.Manifest, string, error) {
	if h.bundles != nil {
		bundle, ok := h.bundles[id]
		if !ok {
			return protocol.Manifest{}, "", errors.New("plugin is not bundled")
		}
		if !slices.Contains(bundle.Platforms, h.platform) {
			return bundle.Manifest, "", &protocol.Error{Code: protocol.Incompatible, Message: "bundled plugin is unavailable for this platform"}
		}
		return bundle.Manifest, "", nil
	}
	if !identifier.MatchString(id) || len(id) > 90 {
		return protocol.Manifest{}, "", errors.New("invalid plugin ID")
	}
	if h.developmentPackages != nil {
		dir, ok := h.developmentPackages[id]
		if !ok {
			return protocol.Manifest{}, "", errors.New("plugin not supplied by the development launcher")
		}
		m, err := h.readPackage(dir, h.platform)
		if err == nil && m.ID != id {
			err = errors.New("development package identity changed")
		}
		return m, dir, err
	}
	base := filepath.Join(h.packages, id)
	versions, err := os.ReadDir(base)
	if err != nil {
		return protocol.Manifest{}, "", err
	}
	if len(versions) != 1 || !versions[0].IsDir() || !version.MatchString(versions[0].Name()) {
		return protocol.Manifest{}, "", errors.New("invalid installed package version directory")
	}
	dir := filepath.Join(base, versions[0].Name())
	m, err := h.readPackage(dir, currentPlatform())
	if err == nil && (m.ID != id || m.Version != versions[0].Name()) {
		err = errors.New("installed package identity changed")
	}
	return m, dir, err
}

func (h *Host) list() ([]Package, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var ids []string
	if h.bundles != nil {
		for id := range h.bundles {
			ids = append(ids, id)
		}
	} else if h.developmentPackages != nil {
		for id := range h.developmentPackages {
			ids = append(ids, id)
		}
	} else {
		dirs, err := os.ReadDir(h.packages)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		for _, dir := range dirs {
			if dir.IsDir() && identifier.MatchString(dir.Name()) {
				ids = append(ids, dir.Name())
			}
		}
	}
	slices.Sort(ids)
	result := make([]Package, 0, len(ids))
	for _, id := range ids {
		item := Package{ID: id, State: "disabled"}
		if bundle, ok := h.bundles[id]; ok {
			item.Bundle = &bundle.BundleInfo
		}
		if a := h.sessions[id]; a != nil {
			item.Manifest, item.State = a.Manifest, "activating"
			if a.ready.Load() {
				item.State = "active"
			}
		} else {
			var err error
			item.Manifest, _, err = h.load(id)
			if err != nil {
				item.State, item.Diagnostic = "incompatible", err.Error()
			} else if failure := h.failures[id]; failure != "" {
				item.State, item.Diagnostic = "failed", failure
			}
		}
		item.Dictionaries = item.Manifest.Dictionaries
		result = append(result, item)
	}
	return result, nil
}

func (h *Host) install(source string) error {
	if h.bundles != nil || strings.HasPrefix(h.platform, "android-") {
		return errBundledOnly
	}
	if !filepath.IsAbs(source) {
		return errors.New("choose an absolute local package directory")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	m, err := h.readPackage(source, currentPlatform())
	if err != nil {
		return err
	}
	if h.developmentPackages != nil {
		return errors.New("plugin catalog is supplied by the development launcher")
	}
	if err := os.MkdirAll(h.packages, 0700); err != nil {
		return err
	}
	target := filepath.Join(h.packages, m.ID)
	if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
		return errors.New("plugin already installed; uninstall before reinstalling")
	}
	stage, err := os.MkdirTemp(h.packages, ".install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	dir := filepath.Join(stage, m.Version)
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	if err := copyPackage(source, dir); err != nil {
		return err
	}
	copied, err := h.readPackage(dir, currentPlatform())
	if err != nil {
		return err
	}
	if copied.ID != m.ID || copied.Version != m.Version {
		return errors.New("source changed during installation")
	}
	return os.Rename(stage, target)
}

func (h *Host) uninstall(id string) error {
	if h.bundles != nil || strings.HasPrefix(h.platform, "android-") {
		return errBundledOnly
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.developmentPackages != nil {
		return errors.New("plugin catalog is supplied by the development launcher")
	}
	if !identifier.MatchString(id) || len(id) > 90 || h.sessions[id] != nil {
		return errors.New("plugin must be installed and disabled")
	}
	dir := filepath.Join(h.packages, id)
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return errors.New("plugin is not installed")
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	delete(h.failures, id)
	return nil
}

func (h *Host) reserve(id string) (*session, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.ctx == nil || h.ctx.Err() != nil || h.sessions[id] != nil {
		return nil, errors.New("plugin activation unavailable")
	}
	m, dir, err := h.load(id)
	if err != nil {
		return nil, err
	}
	a := &session{Activation: Activation{Manifest: m, Dictionaries: m.Dictionaries, Session: rand.Text()}, dir: dir}
	a.ctx, a.cancel = context.WithCancel(h.ctx)
	a.op.Lock()
	h.sessions[id] = a
	delete(h.failures, id)
	return a, nil
}

func (h *Host) prepare(ctx context.Context, id string) (Activation, error) {
	a, err := h.reserve(id)
	if err != nil {
		return Activation{}, err
	}
	err = h.initialize(ctx, a)
	if err != nil {
		h.finishLocked(a, "Initialization failed: "+err.Error())
		a.op.Unlock()
		h.publish()
		return Activation{}, err
	}
	a.timer = time.AfterFunc(15*time.Second, func() {
		a.op.Lock()
		if !a.ready.Load() {
			h.finishLocked(a, "Workbench activation timed out")
		}
		a.op.Unlock()
		h.publish()
	})
	a.op.Unlock()
	h.publish()
	return a.Activation, nil
}

func (h *Host) initialize(parent context.Context, a *session) error {
	if err := parent.Err(); err != nil {
		return err
	}
	dataDir := filepath.Join(h.data, a.Manifest.ID)
	bundle, bundled := h.bundles[a.Manifest.ID]
	if bundled {
		var err error
		dataDir, err = h.bundledDataDir(a.Manifest.ID)
		if err != nil {
			return err
		}
	} else if err := os.MkdirAll(dataDir, 0700); err != nil {
		return err
	}
	init := protocol.Init{APIVersion: protocol.Version, ID: a.Manifest.ID, Session: a.Session,
		DataDir: dataDir, Permissions: a.Manifest.Permissions}
	if a.Manifest.Entrypoints.Host != "" {
		linked := h.services.Linked[a.Manifest.ID]
		if linked.Backend == nil || linked.Entrypoint != a.Manifest.Entrypoints.Host {
			return unavailable()
		}
		backend, err := h.newBundledBackend(a, init, Bundle{Backend: linked.Backend})
		if err != nil {
			return err
		}
		a.backend = backend
		return nil
	}
	if bundled {
		backend, err := h.newBundledBackend(a, init, bundle)
		if err != nil {
			return err
		}
		a.backend = backend
		return nil
	}
	return h.initializeSubprocess(parent, a, init)
}

func (h *Host) find(id, token string) *session {
	h.mu.Lock()
	defer h.mu.Unlock()
	a := h.sessions[id]
	if a == nil || a.Session != token {
		return nil
	}
	return a
}

func (h *Host) current(a *session) bool { return h.find(a.Manifest.ID, a.Session) == a }

func (h *Host) commit(ctx context.Context, id, token string) error {
	a := h.find(id, token)
	if a == nil {
		return errors.New("activation expired")
	}
	a.op.Lock()
	defer a.op.Unlock()
	if !h.current(a) || a.active.Load() || a.ctx.Err() != nil {
		return errors.New("activation unavailable")
	}
	a.timer.Stop()
	if err := h.register(a); err != nil {
		h.finishLocked(a, "Registration failed: "+err.Error())
		h.publish()
		return err
	}
	if len(a.Manifest.DataSchemas) > 0 {
		if h.services.Data == nil {
			h.finishLocked(a, "Registration failed: "+data.ErrUnavailable.Error())
			h.publish()
			return data.ErrUnavailable
		}
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		stop := context.AfterFunc(a.ctx, cancel)
		defer stop()
		if err := h.services.Data.RegisterPluginSchemas(ctx, a.Manifest.ID, a.Manifest.DataSchemas); err != nil {
			h.finishLocked(a, "Registration failed: "+err.Error())
			h.publish()
			return err
		}
	}
	// The activate callback may use its granted host APIs. A failed callback
	// immediately invalidates the session and releases both native catalogs.
	a.active.Store(true)
	if a.backend != nil {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		stop := context.AfterFunc(a.ctx, cancel)
		defer stop()
		err := a.backend.activate(ctx)
		if err = errors.Join(err, ctx.Err(), a.ctx.Err()); err != nil {
			h.finishLocked(a, "Activation failed: "+err.Error())
			h.publish()
			return err
		}
	}
	a.ready.Store(true)
	h.publish()
	return nil
}

func (h *Host) finish(a *session, diagnostic string) {
	a.cancel()
	a.op.Lock()
	defer a.op.Unlock()
	if h.finishLocked(a, diagnostic) {
		h.publish()
	}
}

func (h *Host) finishLocked(a *session, diagnostic string) bool {
	if !h.current(a) {
		return false
	}
	a.active.Store(false)
	a.ready.Store(false)
	a.cancel()
	if a.timer != nil {
		a.timer.Stop()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1300*time.Millisecond)
	defer cancel()
	// Cancelling registered operations reaches RPC handlers before shutdown.
	_ = a.scope.Close(ctx)
	if a.backend != nil {
		a.backend.stop(ctx)
	}
	id := a.Manifest.ID
	h.mu.Lock()
	delete(h.sessions, id)
	if diagnostic != "" {
		h.failures[id] = diagnostic
	}
	h.mu.Unlock()
	return true
}

func (h *Host) stop(ctx context.Context) error {
	h.mu.Lock()
	var pending []*session
	for _, a := range h.sessions {
		pending = append(pending, a)
	}
	h.mu.Unlock()
	done := make(chan struct{}, len(pending))
	for _, a := range pending {
		go func() {
			h.finish(a, "")
			done <- struct{}{}
		}()
	}
	for range pending {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-done:
		}
	}
	return nil
}

func (h *Host) document(id, token string) (string, error) {
	a := h.find(id, token)
	if a == nil || !a.ready.Load() || a.Manifest.Entrypoints.Frontend == "" {
		return "", errors.New("plugin frontend unavailable")
	}
	root, err := os.OpenRoot(a.dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	data, err := readBounded(root, a.Manifest.Entrypoints.Frontend, maxFrontend)
	if err != nil {
		return "", fmt.Errorf("load plugin frontend: %w", err)
	}
	return strings.TrimPrefix(string(data), "\uFEFF"), nil
}
