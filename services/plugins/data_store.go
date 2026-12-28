package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/protocol"
	dataservice "github.com/pavlith/milo/services/data"
)

func dataStoreError(err error) *protocol.Error {
	switch {
	case errors.Is(err, dataservice.ErrPermission):
		return denied()
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return &protocol.Error{Code: protocol.Cancelled, Message: "request cancelled"}
	case errors.Is(err, dataservice.ErrInvalid), errors.Is(err, dataservice.ErrValue), errors.Is(err, dataservice.ErrRecordSize):
		return invalid()
	case errors.Is(err, dataservice.ErrUnavailable), errors.Is(err, dataservice.ErrNotFound):
		return unavailable()
	case errors.Is(err, dataservice.ErrConflict), errors.Is(err, dataservice.ErrRevision), errors.Is(err, dataservice.ErrRecordRevision), errors.Is(err, dataservice.ErrUnsafeSchema), errors.Is(err, dataservice.ErrRelation):
		return &protocol.Error{Code: dataapi.ConflictCode, Message: "data store conflict"}
	default:
		return &protocol.Error{Code: protocol.Internal, Message: "data store operation failed"}
	}
}

// storeCall is entered only after active session validation in Host.call.
// The owner comes exclusively from the session, never the request.
func (h *Host) storeCall(ctx context.Context, a *session, method string, params json.RawMessage) (any, *protocol.Error) {
	if !a.grant(method) {
		return nil, denied()
	}
	store := h.services.Data
	if store == nil {
		return nil, unavailable()
	}
	var wire dataapi.Request
	if len(params) > protocol.MaxDataRequest || protocol.Decode(params, &wire) != nil || !protocol.ValidObject(wire.Input) {
		return nil, invalid()
	}
	switch wire.Operation {
	case "collection.create", "collection.update", "collection.delete", "group.create", "group.rename", "group.delete", "schema.replace", "schema.migrate", "indexes.replace", "computed.replace", "views.replace", "package.import":
		if !a.grant(dataapi.SchemaPermission) {
			return nil, denied()
		}
	case "schema.resolve":
		var req dataapi.NamespaceRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		if !slices.ContainsFunc(a.Manifest.DataSchemas, func(d dataapi.Declaration) bool { return d.Namespace == req.Namespace }) {
			return nil, unavailable()
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(a.ctx, cancel)
	defer stop()
	encoded, err := store.Execute(ctx, a.Manifest.ID, method, wire)
	if err != nil {
		return nil, dataStoreError(err)
	}
	if len(encoded) > protocol.MaxDataReply {
		return nil, &protocol.Error{Code: protocol.InvalidArguments, Message: "data store response exceeds transport limit; reduce page size or project fewer fields"}
	}
	return json.RawMessage(encoded), nil
}
