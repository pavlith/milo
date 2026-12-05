package plugins

import (
	"context"
	"encoding/json"
	"path/filepath"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

// backend is the execution boundary. Catalogs and capabilities are owned by Host.
type backend interface {
	available() bool
	activate(context.Context) error
	stop(context.Context)
	invoke(context.Context, protocol.Reference) error
	query(context.Context, protocol.Query) ([]protocol.Result, error)
	runTask(context.Context, protocol.Task) error
	queryData(context.Context, protocol.DataRequest) (json.RawMessage, error)
	integration(context.Context, protocol.DataRequest) (protocol.IntegrationResult, error)
}

type subprocessBackend struct{ *process }

func (p subprocessBackend) available() bool { return p.peer.Err() == nil }
func (p subprocessBackend) activate(ctx context.Context) error {
	return p.peer.Call(ctx, "extension/activate", nil, nil)
}
func (p subprocessBackend) invoke(ctx context.Context, ref protocol.Reference) error {
	return p.peer.Call(ctx, "action/invoke", ref, nil)
}
func (p subprocessBackend) query(ctx context.Context, query protocol.Query) ([]protocol.Result, error) {
	var results []protocol.Result
	err := p.peer.Call(ctx, "search/query", query, &results)
	return results, err
}
func (p subprocessBackend) runTask(ctx context.Context, task protocol.Task) error {
	return p.peer.Call(ctx, "task/run", task, nil)
}

func (p subprocessBackend) queryData(ctx context.Context, req protocol.DataRequest) (json.RawMessage, error) {
	var value json.RawMessage
	err := p.peer.Call(ctx, "data/query", req, &value)
	return value, err
}

func (h *Host) initializeSubprocess(parent context.Context, a *session, init protocol.Init) error {
	entry := a.Manifest.Entrypoints.Backend[currentPlatform()]
	if entry == "" {
		return nil
	}
	p, err := startProcess(filepath.Join(a.dir, filepath.FromSlash(entry)), a.dir, h.handler(a))
	if err != nil {
		return err
	}
	a.backend = subprocessBackend{p}
	go func() {
		<-p.done
		h.finish(a, "Plugin subprocess exited")
	}()
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	var ready protocol.Ready
	if err := p.peer.Call(ctx, "extension/initialize", init, &ready); err != nil {
		return err
	}
	if ready.APIVersion != protocol.Version || ready.Session != a.Session {
		return &protocol.Error{Code: protocol.Incompatible, Message: "incompatible plugin handshake"}
	}
	return nil
}

func (p subprocessBackend) integration(ctx context.Context, req protocol.DataRequest) (protocol.IntegrationResult, error) {
	var value protocol.IntegrationResult
	err := p.peer.Call(ctx, "integration/invoke", req, &value)
	return value, err
}
