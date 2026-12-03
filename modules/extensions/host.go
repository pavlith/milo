// Package extensions manages explicitly trusted, locally installed extensions.
package extensions

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pavlith/milo/core/module"
	"github.com/pavlith/milo/modules/action"
	"github.com/pavlith/milo/modules/logger"
	"github.com/pavlith/milo/modules/notify"
	"github.com/pavlith/milo/modules/search"
	"github.com/pavlith/milo/modules/settings"
	"github.com/pavlith/milo/modules/task"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const ID = "extensions"

type Services struct {
	Actions  *action.Service
	Search   *search.Service
	Logger   *logger.Service
	Notify   *notify.Service
	Settings *settings.Service
	Tasks    *task.Service
}

type Package struct {
	ID         string            `json:"id"`
	Manifest   protocol.Manifest `json:"manifest"`
	State      string            `json:"state"`
	Diagnostic string            `json:"diagnostic,omitempty"`
}

type Activation struct {
	Manifest protocol.Manifest `json:"manifest"`
	Session  string            `json:"session"`
}

type session struct {
	Activation
	dir    string
	proc   *process
	scope  module.Scope
	tasks  *task.Owner
	op     sync.Mutex
	active atomic.Bool
	timer  *time.Timer
}

type Host struct {
	packages string
	data     string
	services Services
	changed  func()

	mu       sync.Mutex
	ctx      context.Context
	sessions map[string]*session
	failures map[string]string
}

func New(data string, services Services, changed func()) *Host {
	base := filepath.Join(data, "extensions")
	return &Host{packages: filepath.Join(base, "packages"), data: filepath.Join(base, "data"),
		services: services, changed: changed, sessions: make(map[string]*session), failures: make(map[string]string)}
}

func (h *Host) Definition() module.Definition {
	return module.Definition{
		ID: ID, Dependencies: []string{action.ID, search.ID, logger.ID, notify.ID, settings.ID, task.ID},
		Start: func(ctx context.Context, _ *module.Scope) error {
			h.mu.Lock()
			defer h.mu.Unlock()
			h.ctx = ctx
			return nil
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
	if !identifier.MatchString(id) || len(id) > 90 {
		return protocol.Manifest{}, "", errors.New("invalid extension ID")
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
	m, err := readPackage(dir, currentPlatform())
	if err == nil && (m.ID != id || m.Version != versions[0].Name()) {
		err = errors.New("installed package identity changed")
	}
	return m, dir, err
}

func (h *Host) list() ([]Package, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	dirs, err := os.ReadDir(h.packages)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	result := make([]Package, 0, len(dirs))
	for _, dir := range dirs {
		id := dir.Name()
		if !dir.IsDir() || !identifier.MatchString(id) {
			continue
		}
		if a := h.sessions[id]; a != nil {
			state := "activating"
			if a.active.Load() {
				state = "active"
			}
			result = append(result, Package{ID: id, Manifest: a.Manifest, State: state})
			continue
		}
		m, _, err := h.load(id)
		item := Package{ID: id, Manifest: m, State: "disabled"}
		if err != nil {
			item.State, item.Diagnostic = "incompatible", err.Error()
		} else if failure := h.failures[id]; failure != "" {
			item.State, item.Diagnostic = "failed", failure
		}
		result = append(result, item)
	}
	return result, nil
}

func (h *Host) install(source string) error {
	if !filepath.IsAbs(source) {
		return errors.New("choose an absolute local package directory")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	m, err := readPackage(source, currentPlatform())
	if err != nil {
		return err
	}
	if err := os.MkdirAll(h.packages, 0700); err != nil {
		return err
	}
	target := filepath.Join(h.packages, m.ID)
	if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
		return errors.New("extension already installed; uninstall before reinstalling")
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
	copied, err := readPackage(dir, currentPlatform())
	if err != nil {
		return err
	}
	if copied.ID != m.ID || copied.Version != m.Version {
		return errors.New("source changed during installation")
	}
	return os.Rename(stage, target)
}

func (h *Host) uninstall(id string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !identifier.MatchString(id) || len(id) > 90 || h.sessions[id] != nil {
		return errors.New("extension must be installed and disabled")
	}
	dir := filepath.Join(h.packages, id)
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return errors.New("extension is not installed")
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
		return nil, errors.New("extension activation unavailable")
	}
	m, dir, err := h.load(id)
	if err != nil {
		return nil, err
	}
	a := &session{Activation: Activation{Manifest: m, Session: rand.Text()}, dir: dir}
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
		if !a.active.Load() {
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
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return err
	}
	entry := a.Manifest.Entrypoints.Backend[currentPlatform()]
	if entry == "" {
		return nil
	}
	p, err := startProcess(filepath.Join(a.dir, filepath.FromSlash(entry)), a.dir, h.handler(a))
	if err != nil {
		return err
	}
	a.proc = p
	go func() {
		<-p.done
		h.finish(a, "Extension subprocess exited")
	}()
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	init := protocol.Init{APIVersion: protocol.Version, ID: a.Manifest.ID, Session: a.Session,
		DataDir: dataDir, Permissions: a.Manifest.Permissions}
	var ready protocol.Ready
	if err := p.peer.Call(ctx, "extension/initialize", init, &ready); err != nil {
		return err
	}
	if ready.APIVersion != protocol.Version || ready.Session != a.Session {
		return &protocol.Error{Code: protocol.Incompatible, Message: "incompatible extension handshake"}
	}
	return nil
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
	if !h.current(a) || a.active.Load() {
		return errors.New("activation unavailable")
	}
	a.timer.Stop()
	if err := h.register(a); err != nil {
		h.finishLocked(a, "Registration failed: "+err.Error())
		h.publish()
		return err
	}
	// The activate callback may use its granted host APIs. A failed callback
	// immediately invalidates the session and releases both native catalogs.
	a.active.Store(true)
	if a.proc != nil {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		if err := a.proc.peer.Call(ctx, "extension/activate", nil, nil); err != nil {
			h.finishLocked(a, "Activation failed: "+err.Error())
			h.publish()
			return err
		}
	}
	h.publish()
	return nil
}

func (h *Host) finish(a *session, diagnostic string) {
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
	if a.timer != nil {
		a.timer.Stop()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1300*time.Millisecond)
	defer cancel()
	// Cancelling registered operations reaches RPC handlers before shutdown.
	_ = a.scope.Close(ctx)
	if a.proc != nil {
		a.proc.stop(ctx)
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
	if a == nil || !a.active.Load() || a.Manifest.Entrypoints.Frontend == "" {
		return "", errors.New("extension frontend unavailable")
	}
	root, err := os.OpenRoot(a.dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	data, err := readBounded(root, a.Manifest.Entrypoints.Frontend, maxFrontend)
	if err != nil {
		return "", fmt.Errorf("load extension frontend: %w", err)
	}
	return strings.TrimPrefix(string(data), "\uFEFF"), nil
}
