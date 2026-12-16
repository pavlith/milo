package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

// Workbench is solely for the trusted native UI. Child frames see a separate
// MessagePort API without package management or session tokens.
type Workbench struct {
	host     *Host
	saveFile fileSaver
}

func NewWorkbench(host *Host) *Workbench { return &Workbench{host: host} }

func (w *Workbench) List() ([]Package, error) { return w.host.list() }

func (w *Workbench) Install(directory string) error {
	err := w.host.install(directory)
	if err == nil {
		w.host.publish()
	}
	return err
}

func (w *Workbench) Uninstall(id string) error {
	err := w.host.uninstall(id)
	if err == nil {
		w.host.publish()
	}
	return err
}

func (w *Workbench) Prepare(ctx context.Context, id string) (Activation, error) {
	return w.host.prepare(ctx, id)
}

func (w *Workbench) Commit(ctx context.Context, id, token string) error {
	return w.host.commit(ctx, id, token)
}

func (w *Workbench) Active(id string) (Activation, error) {
	w.host.mu.Lock()
	defer w.host.mu.Unlock()
	if a := w.host.sessions[id]; a != nil && a.ready.Load() {
		return a.Activation, nil
	}
	return Activation{}, errors.New("plugin is inactive")
}

func (w *Workbench) Deactivate(id, token string) {
	if a := w.host.find(id, token); a != nil {
		w.host.finish(a, "")
	}
}

// Reject rolls back a trusted Workbench that could not mount a session.
func (w *Workbench) Reject(id, token, reason string) {
	if len(reason) > 1024 {
		reason = "Workbench contribution registration failed"
	}
	if a := w.host.find(id, token); a != nil {
		w.host.finish(a, "Workbench registration failed: "+reason)
	}
}

func (w *Workbench) Document(id, token string) (string, error) { return w.host.document(id, token) }

type Reply struct {
	JSON  string          `json:"json"`
	Error *protocol.Error `json:"error,omitempty"`
}

func (w *Workbench) Call(ctx context.Context, id, token, method, payload string) Reply {
	if len(payload) > 16<<10 || !json.Valid([]byte(payload)) {
		return Reply{Error: invalid()}
	}
	timeout := time.Second
	if method == integrationResolve {
		timeout = 5 * time.Second
	} else if method == linkMetadataFetch {
		timeout = 8 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	data, failure := w.host.call(ctx, w.host.find(id, token), true, method, json.RawMessage(payload))
	if failure != nil {
		return Reply{Error: failure}
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return Reply{Error: &protocol.Error{Code: protocol.Internal, Message: "invalid result"}}
	}
	return Reply{JSON: string(encoded)}
}
