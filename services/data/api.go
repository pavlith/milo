package data

import (
	"context"
	"encoding/json"
	"errors"
	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func mutationReceipts(results []CollectionMutationResult) []dataapi.CollectionReceipt {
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

// Execute is the host-authorized operation router. Adapters derive owner from
// their own trusted session and enforce transport bounds before calling it.
func (s *Service) Execute(ctx context.Context, owner, method string, wire dataapi.Request) (json.RawMessage, error) {
	if !validOwner(owner) || !protocol.ValidObject(wire.Input) {
		// Workbench has its own bounded transport. Plugin RPCs always retain
		// the smaller SDK limit, including previews.
		if owner != UserOwner || len(wire.Input) > MaxBatchBytes || len(wire.Input) == 0 || wire.Input[0] != '{' || !json.Valid(wire.Input) {
			return nil, ErrInvalid
		}
	}
	var value any
	var err error
	switch wire.Operation {
	case "package.export":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.PackageExportRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ExportPackage(ctx, owner, req.IDs)
	case "package.import":
		if method != dataapi.WriteMethod {
			return nil, ErrPermission
		}
		var req dataapi.PackageImportRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ImportPackage(ctx, owner, req.Payload, req.Preview)
	case "resource.resolve":
		if owner != UserOwner || method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req struct {
			Refs []protocol.ResourceRef `json:"refs"`
		}
		if protocol.Decode(wire.Input, &req) != nil || len(req.Refs) == 0 || len(req.Refs) > 8 {
			return nil, ErrInvalid
		}
		descriptors := make([]protocol.ResourceDescriptor, 0, len(req.Refs))
		for _, ref := range req.Refs {
			p, _, failure := s.ResourceSnapshot(ctx, ref)
			d := protocol.ResourceDescriptor{Ref: ref, Status: "available", Resource: &p}
			if failure != nil {
				d.Resource = nil
				d.Status = "unavailable"
				if errors.Is(failure, ErrNotFound) {
					d.Status = "missing"
				}
			}
			descriptors = append(descriptors, d)
		}
		value = descriptors
	case "resource.preview":
		if owner != UserOwner || method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req struct {
			Ref protocol.ResourceRef `json:"ref"`
		}
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		var p protocol.ResourceProjection
		var body string
		p, body, err = s.ResourceSnapshot(ctx, req.Ref)
		value = map[string]any{"ref": p.Ref, "fields": []any{map[string]any{"label": map[string]string{"en": "Properties", "ru": "Свойства"}, "value": boundedDataText(body, 512)}}}

	case "provider.list":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.Empty
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ListProviders(ctx, owner)
	case "provider.search":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req struct {
			ID    string `json:"id"`
			Query string `json:"query"`
			Limit int    `json:"limit"`
		}
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ProviderSearch(ctx, owner, req.ID, req.Query, req.Limit)
	case "provider.get":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req struct {
			ID  string               `json:"id"`
			Ref protocol.ResourceRef `json:"ref"`
		}
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ProviderGet(ctx, owner, req.ID, req.Ref)

	case "schema.migrate":
		var req dataapi.SchemaMigrationRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		if (req.Preview && method != dataapi.ReadMethod) || (!req.Preview && method != dataapi.WriteMethod) {
			return nil, ErrPermission
		}
		value, err = s.MigrateSchema(ctx, owner, req)

	case "group.rename":
		if method != dataapi.WriteMethod {
			return nil, ErrPermission
		}
		var req dataapi.CreateRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.RenameGroup(ctx, owner, req.ID, req.Name)
	case "group.delete":
		if method != dataapi.WriteMethod {
			return nil, ErrPermission
		}
		var req dataapi.GroupRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		err = s.DeleteGroup(ctx, owner, req.ID)
		value = dataapi.Empty{}
	case "collection.update":
		if method != dataapi.WriteMethod {
			return nil, ErrPermission
		}
		var req dataapi.UpdateCollectionRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.UpdateCollection(ctx, owner, req.CollectionID, req.Revision, req.Name, req.Archived)
	case "collection.dependencies":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.CollectionRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.InspectDependencies(ctx, owner, req.CollectionID)
	case "collection.delete":
		if method != dataapi.WriteMethod {
			return nil, ErrPermission
		}
		var req dataapi.DeleteCollectionRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		err = s.DeleteCollection(ctx, owner, req.CollectionID, req.Revision, req.Confirm)
		value = dataapi.Empty{}

	case "field.types":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.Empty
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value = FieldTypes()
	case "group.list":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.PageRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ListGroups(ctx, owner, req.After, req.Limit)
	case "group.create":
		if method != dataapi.WriteMethod {
			return nil, ErrPermission
		}
		var req dataapi.CreateRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.CreateGroup(ctx, owner, req.ID, req.Name)
	case "collection.list":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.PageRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ListCollections(ctx, owner, req.After, req.Limit)
	case "collection.get":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.CollectionRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.GetCollection(ctx, owner, req.CollectionID)
	case "collection.create":
		if method != dataapi.WriteMethod {
			return nil, ErrPermission
		}
		var req dataapi.CreateRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.CreateCollection(ctx, owner, req.ID, req.Name)
	case "schema.resolve":
		if method != dataapi.ReadMethod || owner == UserOwner {
			return nil, ErrPermission
		}
		var req dataapi.NamespaceRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ResolvePluginSchema(ctx, owner, req.Namespace)
	case "schema.get":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.CollectionRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.GetSchema(ctx, owner, req.CollectionID)
	case "schema.replace":
		if method != dataapi.WriteMethod {
			return nil, ErrPermission
		}
		var req dataapi.ReplaceSchemaRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		var result CollectionSchema
		result, err = s.ReplaceSchema(ctx, owner, req.CollectionID, req.Revision, req.GroupID, req.Fields)
		value = dataapi.RevisionReceipt{Revision: result.Collection.Revision}
	case "record.find":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.RecordProjectionRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.FindRecord(ctx, owner, req.CollectionID, req.RecordID, req.Fields)
	case "record.get":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.RecordRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.GetRecord(ctx, owner, req.CollectionID, req.RecordID)
	case "record.list":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.ListRecordsRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ListRecords(ctx, owner, req.CollectionID, req.After, req.Limit)
	case "record.query":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.QueryRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.QueryRecords(ctx, owner, req.CollectionID, req.Query)
	case "record.mutate", "record.preview":
		if method != dataapi.WriteMethod {
			return nil, ErrPermission
		}
		var req dataapi.MutationRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		var result []CollectionMutationResult
		if wire.Operation == "record.preview" {
			result, err = s.PreviewCollections(ctx, owner, req.Collections)
		} else {
			result, err = s.MutateCollections(ctx, owner, req.Collections)
		}
		value = mutationReceipts(result)
	case "indexes.get":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.CollectionRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.GetIndexes(ctx, owner, req.CollectionID)
	case "indexes.replace":
		if method != dataapi.WriteMethod {
			return nil, ErrPermission
		}
		var req dataapi.ReplaceIndexesRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		var result IndexCatalog
		result, err = s.ReplaceIndexes(ctx, owner, req.CollectionID, req.Revision, req.Indexes)
		value = dataapi.RevisionReceipt{Revision: result.SchemaRevision}
	case "relation.list":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.RelationRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ListRecordRelations(ctx, owner, req.CollectionID, req.RecordID, req.Offset, req.Limit)
	case "relation.backlinks":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.BacklinkRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ListBacklinks(ctx, owner, req.Target, req.Offset, req.Limit)
	case "computed.list":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.CollectionRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ListComputed(ctx, owner, req.CollectionID)
	case "computed.read":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.ReadComputedRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ReadComputed(ctx, owner, req.CollectionID, req.RecordID, req.Revision)
	case "computed.replace":
		if method != dataapi.WriteMethod {
			return nil, ErrPermission
		}
		var req dataapi.ReplaceComputedRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		var revision int64
		revision, err = s.ReplaceComputed(ctx, owner, req.CollectionID, req.Revision, req.Definitions)
		value = dataapi.RevisionReceipt{Revision: revision}
	case "changes.list":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.ChangeQuery
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ListChanges(ctx, owner, req)
	case "views.list":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.CollectionRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.ListViews(ctx, owner, req.CollectionID)
	case "views.replace":
		if method != dataapi.WriteMethod {
			return nil, ErrPermission
		}
		var req dataapi.ReplaceViewsRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		var result ViewCatalog
		result, err = s.ReplaceViews(ctx, owner, req.CollectionID, req.Revision, req.Views)
		value = dataapi.RevisionReceipt{Revision: result.SchemaRevision}
	case "views.query":
		if method != dataapi.ReadMethod {
			return nil, ErrPermission
		}
		var req dataapi.QueryViewRequest
		if protocol.Decode(wire.Input, &req) != nil {
			return nil, ErrInvalid
		}
		value, err = s.QueryView(ctx, owner, req.CollectionID, req.ViewID, req.Revision, req.After, req.Limit)
	default:
		return nil, ErrInvalid
	}
	if err != nil {
		return nil, err
	}
	return json.Marshal(value)
}
