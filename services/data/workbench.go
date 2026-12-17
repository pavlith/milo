package data

import (
	"context"
	"encoding/json"
	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Workbench is bound only in the trusted native host. It cannot select another
// owner's storage; plugins continue through their session-authorized RPC.
type Workbench struct{ service *Service }

const UserOwner = "milo.user"

func NewWorkbench(service *Service) *Workbench { return &Workbench{service} }
func (w *Workbench) Read(ctx context.Context, request string) (string, error) {
	return w.call(ctx, dataapi.ReadMethod, request)
}
func (w *Workbench) Write(ctx context.Context, request string) (string, error) {
	return w.call(ctx, dataapi.WriteMethod, request)
}
func (w *Workbench) call(ctx context.Context, method, request string) (string, error) {
	if w.service == nil {
		return "", ErrUnavailable
	}
	if len(request) > MaxBatchBytes {
		return "", ErrRecordSize
	}
	var wire dataapi.Request
	if protocol.Decode(json.RawMessage(request), &wire) != nil {
		return "", ErrInvalid
	}
	raw, err := w.service.Execute(ctx, UserOwner, method, wire)
	if err != nil {
		return "", err
	}
	if len(raw) > MaxBatchBytes {
		return "", ErrRecordSize
	}
	return string(raw), nil
}
