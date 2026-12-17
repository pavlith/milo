package plugins

import (
	"context"
	"encoding/json"
	"errors"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/protocol"
	dataservice "github.com/pavlith/milo/services/data"
)

func mutationReceipts(results []dataservice.CollectionMutationResult) []dataapi.CollectionReceipt {
	out := make([]dataapi.CollectionReceipt, 0, len(results))
	for _, collection := range results {
		item := dataapi.CollectionReceipt{CollectionID: collection.CollectionID, Results: make([]dataapi.MutationReceipt, 0, len(collection.Results))}
		for _, result := range collection.Results {
			receipt := dataapi.MutationReceipt{ID: result.ID, Deleted: result.Record == nil}
			if result.Record != nil {
				receipt.Revision = result.Record.Revision
			}
			item.Results = append(item.Results, receipt)
		}
		out = append(out, item)
	}
	return out
}

func dataStoreError(err error) *protocol.Error {
	switch {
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
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(a.ctx, cancel)
	defer stop()
	owner := a.Manifest.ID
	var value any
	var err error
	switch wire.Operation {
	case "field.types":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.Empty
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value = dataservice.FieldTypes()
	case "group.list":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.PageRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.ListGroups(ctx, owner, req.After, req.Limit)
	case "group.create":
		if method != dataapi.WriteMethod {
			return nil, denied()
		}
		var req dataapi.CreateRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.CreateGroup(ctx, owner, req.ID, req.Name)
	case "collection.list":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.PageRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.ListCollections(ctx, owner, req.After, req.Limit)
	case "collection.get":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.CollectionRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.GetCollection(ctx, owner, req.CollectionID)
	case "collection.create":
		if method != dataapi.WriteMethod {
			return nil, denied()
		}
		var req dataapi.CreateRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.CreateCollection(ctx, owner, req.ID, req.Name)
	case "schema.get":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.CollectionRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.GetSchema(ctx, owner, req.CollectionID)
	case "schema.replace":
		if method != dataapi.WriteMethod {
			return nil, denied()
		}
		var req dataapi.ReplaceSchemaRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		var result dataservice.CollectionSchema
		result, err = store.ReplaceSchema(ctx, owner, req.CollectionID, req.Revision, req.GroupID, req.Fields)
		value = dataapi.RevisionReceipt{Revision: result.Collection.Revision}
	case "record.get":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.RecordRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.GetRecord(ctx, owner, req.CollectionID, req.RecordID)
	case "record.list":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.ListRecordsRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.ListRecords(ctx, owner, req.CollectionID, req.After, req.Limit)
	case "record.query":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.QueryRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.QueryRecords(ctx, owner, req.CollectionID, req.Query)
	case "record.mutate":
		if method != dataapi.WriteMethod {
			return nil, denied()
		}
		var req dataapi.MutationRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		var result []dataservice.CollectionMutationResult
		result, err = store.MutateCollections(ctx, owner, req.Collections)
		value = mutationReceipts(result)
	case "indexes.get":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.CollectionRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.GetIndexes(ctx, owner, req.CollectionID)
	case "indexes.replace":
		if method != dataapi.WriteMethod {
			return nil, denied()
		}
		var req dataapi.ReplaceIndexesRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		var result dataservice.IndexCatalog
		result, err = store.ReplaceIndexes(ctx, owner, req.CollectionID, req.Revision, req.Indexes)
		value = dataapi.RevisionReceipt{Revision: result.SchemaRevision}
	case "relation.list":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.RelationRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.ListRecordRelations(ctx, owner, req.CollectionID, req.RecordID, req.Offset, req.Limit)
	case "relation.backlinks":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.BacklinkRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.ListBacklinks(ctx, owner, req.Target, req.Offset, req.Limit)
	case "computed.list":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.CollectionRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.ListComputed(ctx, owner, req.CollectionID)
	case "computed.read":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.ReadComputedRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.ReadComputed(ctx, owner, req.CollectionID, req.RecordID, req.Revision)
	case "computed.replace":
		if method != dataapi.WriteMethod {
			return nil, denied()
		}
		var req dataapi.ReplaceComputedRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		var revision int64
		revision, err = store.ReplaceComputed(ctx, owner, req.CollectionID, req.Revision, req.Definitions)
		value = dataapi.RevisionReceipt{Revision: revision}
	case "changes.list":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.ChangeQuery
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.ListChanges(ctx, owner, req)
	case "views.list":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.CollectionRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.ListViews(ctx, owner, req.CollectionID)
	case "views.replace":
		if method != dataapi.WriteMethod {
			return nil, denied()
		}
		var req dataapi.ReplaceViewsRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		var result dataservice.ViewCatalog
		result, err = store.ReplaceViews(ctx, owner, req.CollectionID, req.Revision, req.Views)
		value = dataapi.RevisionReceipt{Revision: result.SchemaRevision}
	case "views.query":
		if method != dataapi.ReadMethod {
			return nil, denied()
		}
		var req dataapi.QueryViewRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, invalid()
		}
		value, err = store.QueryView(ctx, owner, req.CollectionID, req.ViewID, req.Revision, req.After, req.Limit)
	default:
		return nil, invalid()
	}
	if err != nil {
		return nil, dataStoreError(err)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, &protocol.Error{Code: protocol.Internal, Message: "invalid data store result"}
	}
	if len(encoded) > protocol.MaxDataReply {
		return nil, &protocol.Error{Code: protocol.InvalidArguments, Message: "data store response exceeds transport limit; reduce page size or project fewer fields"}
	}
	return json.RawMessage(encoded), nil
}
