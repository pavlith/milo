package data

import (
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const (
	ReadMethod       = "data.store.read"
	WriteMethod      = "data.store.write"
	SchemaPermission = "data.store.schema"
	ConflictCode     = -32004
)

// Request never carries an owner. The host derives it from the activation.
type Request struct {
	Operation string          `json:"operation"`
	Input     json.RawMessage `json:"input"`
}

type Empty struct{}
type NamespaceRequest struct {
	Namespace string `json:"namespace"`
}
type PageRequest struct {
	After string `json:"after,omitempty"`
	Limit int    `json:"limit"`
}
type CollectionRequest struct {
	CollectionID string `json:"collectionId"`
}
type CreateRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type ReplaceSchemaRequest struct {
	CollectionID string  `json:"collectionId"`
	Revision     int64   `json:"revision"`
	GroupID      string  `json:"groupId,omitempty"`
	Fields       []Field `json:"fields"`
}
type RecordRequest struct {
	CollectionID string `json:"collectionId"`
	RecordID     string `json:"recordId"`
}
type ListRecordsRequest struct {
	CollectionID string `json:"collectionId"`
	After        string `json:"after,omitempty"`
	Limit        int    `json:"limit"`
}
type QueryRequest struct {
	CollectionID string      `json:"collectionId"`
	Query        RecordQuery `json:"query"`
}
type MutationRequest struct {
	Collections []CollectionMutation `json:"collections"`
}
type MutationReceipt struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision,omitempty"`
	Deleted  bool   `json:"deleted,omitempty"`
}
type CollectionReceipt struct {
	CollectionID string            `json:"collectionId"`
	Results      []MutationReceipt `json:"results"`
}
type RevisionReceipt struct {
	Revision int64 `json:"revision"`
}
type ReplaceIndexesRequest struct {
	CollectionID string      `json:"collectionId"`
	Revision     int64       `json:"revision"`
	Indexes      []IndexSpec `json:"indexes"`
}
type RelationRequest struct {
	CollectionID string `json:"collectionId"`
	RecordID     string `json:"recordId"`
	Offset       int    `json:"offset"`
	Limit        int    `json:"limit"`
}
type BacklinkRequest struct {
	Target protocol.ResourceRef `json:"target"`
	Offset int                  `json:"offset"`
	Limit  int                  `json:"limit"`
}
type ReplaceComputedRequest struct {
	CollectionID string         `json:"collectionId"`
	Revision     int64          `json:"revision"`
	Definitions  []ComputedSpec `json:"definitions"`
}
type ReadComputedRequest struct {
	CollectionID string `json:"collectionId"`
	RecordID     string `json:"recordId"`
	Revision     int64  `json:"revision"`
}
type ReplaceViewsRequest struct {
	CollectionID string     `json:"collectionId"`
	Revision     int64      `json:"revision"`
	Views        []ViewSpec `json:"views"`
}
type QueryViewRequest struct {
	CollectionID string `json:"collectionId"`
	ViewID       string `json:"viewId"`
	Revision     int64  `json:"revision"`
	After        string `json:"after,omitempty"`
	Limit        int    `json:"limit"`
}

type GroupRequest struct {
	ID string `json:"id"`
}
type UpdateCollectionRequest struct {
	CollectionID string `json:"collectionId"`
	Revision     int64  `json:"revision"`
	Name         string `json:"name"`
	Archived     bool   `json:"archived"`
}
type DeleteCollectionRequest struct {
	CollectionID string `json:"collectionId"`
	Revision     int64  `json:"revision"`
	Confirm      bool   `json:"confirm"`
}

// SchemaMigrationRequest explicitly authorizes per-field conversion/deletion.
// Preview executes the same validation in a rolled-back transaction.
type SchemaMigrationRequest struct {
	ReplaceSchemaRequest
	ConvertFields []string     `json:"convertFields,omitempty"`
	DropFields    []string     `json:"dropFields,omitempty"`
	Backfill      RecordValues `json:"backfill,omitempty"`
	Preview       bool         `json:"preview"`
}

type PackageExportRequest struct {
	IDs []string `json:"ids"`
}
type PackageImportRequest struct {
	Payload string `json:"payload"`
	Preview bool   `json:"preview"`
}
type PackageSummary struct {
	Collections []string `json:"collections"`
	Records     int      `json:"records"`
	Fields      int      `json:"fields"`
}

// RecordProjectionRequest distinguishes an empty field projection (metadata)
// from an absent record without reading unrelated large values.
type RecordProjectionRequest struct {
	CollectionID string   `json:"collectionId"`
	RecordID     string   `json:"recordId"`
	Fields       []string `json:"fields"`
}
