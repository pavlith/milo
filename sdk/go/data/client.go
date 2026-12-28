package data

import (
	"context"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/protocol"
)

type CallFunc func(context.Context, string, any, any) error

type Client struct{ call CallFunc }

func NewClient(call CallFunc) *Client { return &Client{call: call} }

func request[T any](ctx context.Context, c *Client, method, operation string, input any) (T, error) {
	var result T
	raw, err := json.Marshal(input)
	if err != nil {
		return result, err
	}
	req := Request{Operation: operation, Input: raw}
	encoded, err := json.Marshal(req)
	if err != nil {
		return result, err
	}
	if len(encoded) > protocol.MaxDataRequest {
		return result, &protocol.Error{Code: protocol.InvalidArguments, Message: "data store request exceeds transport limit"}
	}
	err = c.call(ctx, method, req, &result)
	return result, err
}

func (c *Client) FieldTypes(ctx context.Context, req Empty) ([]FieldType, error) {
	return request[[]FieldType](ctx, c, ReadMethod, "field.types", req)
}

func (c *Client) ListGroups(ctx context.Context, req PageRequest) (GroupPage, error) {
	return request[GroupPage](ctx, c, ReadMethod, "group.list", req)
}

func (c *Client) CreateGroup(ctx context.Context, req CreateRequest) (Group, error) {
	return request[Group](ctx, c, WriteMethod, "group.create", req)
}

func (c *Client) ListCollections(ctx context.Context, req PageRequest) (CollectionPage, error) {
	return request[CollectionPage](ctx, c, ReadMethod, "collection.list", req)
}

func (c *Client) GetCollection(ctx context.Context, req CollectionRequest) (Collection, error) {
	return request[Collection](ctx, c, ReadMethod, "collection.get", req)
}

func (c *Client) CreateCollection(ctx context.Context, req CreateRequest) (Collection, error) {
	return request[Collection](ctx, c, WriteMethod, "collection.create", req)
}

func (c *Client) ResolveSchema(ctx context.Context, namespace string) (Registration, error) {
	return request[Registration](ctx, c, ReadMethod, "schema.resolve", NamespaceRequest{Namespace: namespace})
}

func (c *Client) GetSchema(ctx context.Context, req CollectionRequest) (CollectionSchema, error) {
	return request[CollectionSchema](ctx, c, ReadMethod, "schema.get", req)
}

func (c *Client) ReplaceSchema(ctx context.Context, req ReplaceSchemaRequest) (RevisionReceipt, error) {
	return request[RevisionReceipt](ctx, c, WriteMethod, "schema.replace", req)
}

func (c *Client) GetRecord(ctx context.Context, req RecordRequest) (Record, error) {
	return request[Record](ctx, c, ReadMethod, "record.get", req)
}

func (c *Client) ListRecords(ctx context.Context, req ListRecordsRequest) (RecordPage, error) {
	return request[RecordPage](ctx, c, ReadMethod, "record.list", req)
}

func (c *Client) QueryRecords(ctx context.Context, req QueryRequest) (QueryResult, error) {
	return request[QueryResult](ctx, c, ReadMethod, "record.query", req)
}

func (c *Client) PreviewCollections(ctx context.Context, req MutationRequest) ([]CollectionReceipt, error) {
	return request[[]CollectionReceipt](ctx, c, WriteMethod, "record.preview", req)
}
func (c *Client) MutateCollections(ctx context.Context, req MutationRequest) ([]CollectionReceipt, error) {
	return request[[]CollectionReceipt](ctx, c, WriteMethod, "record.mutate", req)
}

func (c *Client) GetIndexes(ctx context.Context, req CollectionRequest) (IndexCatalog, error) {
	return request[IndexCatalog](ctx, c, ReadMethod, "indexes.get", req)
}

func (c *Client) ReplaceIndexes(ctx context.Context, req ReplaceIndexesRequest) (RevisionReceipt, error) {
	return request[RevisionReceipt](ctx, c, WriteMethod, "indexes.replace", req)
}

func (c *Client) ListRecordRelations(ctx context.Context, req RelationRequest) (RelationPage, error) {
	return request[RelationPage](ctx, c, ReadMethod, "relation.list", req)
}

func (c *Client) ListBacklinks(ctx context.Context, req BacklinkRequest) (RelationPage, error) {
	return request[RelationPage](ctx, c, ReadMethod, "relation.backlinks", req)
}

func (c *Client) ListComputed(ctx context.Context, req CollectionRequest) ([]ComputedSpec, error) {
	return request[[]ComputedSpec](ctx, c, ReadMethod, "computed.list", req)
}

func (c *Client) ReadComputed(ctx context.Context, req ReadComputedRequest) ([]ComputedValue, error) {
	return request[[]ComputedValue](ctx, c, ReadMethod, "computed.read", req)
}

func (c *Client) ReplaceComputed(ctx context.Context, req ReplaceComputedRequest) (RevisionReceipt, error) {
	return request[RevisionReceipt](ctx, c, WriteMethod, "computed.replace", req)
}

func (c *Client) ListChanges(ctx context.Context, req ChangeQuery) (ChangePage, error) {
	return request[ChangePage](ctx, c, ReadMethod, "changes.list", req)
}

func (c *Client) ListViews(ctx context.Context, req CollectionRequest) (ViewCatalog, error) {
	return request[ViewCatalog](ctx, c, ReadMethod, "views.list", req)
}

func (c *Client) ReplaceViews(ctx context.Context, req ReplaceViewsRequest) (RevisionReceipt, error) {
	return request[RevisionReceipt](ctx, c, WriteMethod, "views.replace", req)
}

func (c *Client) QueryView(ctx context.Context, req QueryViewRequest) (QueryResult, error) {
	return request[QueryResult](ctx, c, ReadMethod, "views.query", req)
}

func (c *Client) RenameGroup(ctx context.Context, req CreateRequest) (Group, error) {
	return request[Group](ctx, c, WriteMethod, "group.rename", req)
}
func (c *Client) DeleteGroup(ctx context.Context, req GroupRequest) (Empty, error) {
	return request[Empty](ctx, c, WriteMethod, "group.delete", req)
}
func (c *Client) UpdateCollection(ctx context.Context, req UpdateCollectionRequest) (Collection, error) {
	return request[Collection](ctx, c, WriteMethod, "collection.update", req)
}
func (c *Client) InspectDependencies(ctx context.Context, req CollectionRequest) (CollectionDependencies, error) {
	return request[CollectionDependencies](ctx, c, ReadMethod, "collection.dependencies", req)
}
func (c *Client) DeleteCollection(ctx context.Context, req DeleteCollectionRequest) (Empty, error) {
	return request[Empty](ctx, c, WriteMethod, "collection.delete", req)
}

func (c *Client) MigrateSchema(ctx context.Context, req SchemaMigrationRequest) (SchemaMigrationResult, error) {
	method := WriteMethod
	if req.Preview {
		method = ReadMethod
	}
	return request[SchemaMigrationResult](ctx, c, method, "schema.migrate", req)
}

func (c *Client) ExportPackage(ctx context.Context, req PackageExportRequest) (string, error) {
	return request[string](ctx, c, ReadMethod, "package.export", req)
}
func (c *Client) ImportPackage(ctx context.Context, req PackageImportRequest) (PackageSummary, error) {
	return request[PackageSummary](ctx, c, WriteMethod, "package.import", req)
}

func (c *Client) FindRecord(ctx context.Context, req RecordProjectionRequest) (*Record, error) {
	return request[*Record](ctx, c, ReadMethod, "record.find", req)
}
