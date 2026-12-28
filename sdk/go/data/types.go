// Package data defines the shared wire contract for the system Data Store.
// It has no dependency on the host's SQLite implementation.
package data

import (
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/data/schema"
	"github.com/pavlith/milo/sdk/go/protocol"
)

type Collection struct {
	GroupID  string `json:"groupId,omitempty"`
	Archived bool   `json:"archived"`
	ID       string `json:"id"`
	Owner    string `json:"owner"`
	Name     string `json:"name"`
	Revision int64  `json:"revision"`
	Created  int64  `json:"created"`
	Updated  int64  `json:"updated"`
}

type CollectionPage struct {
	Items []Collection `json:"items"`
	Next  string       `json:"next,omitempty"`
}

type Group struct {
	ID      string `json:"id"`
	Owner   string `json:"owner"`
	Name    string `json:"name"`
	Created int64  `json:"created"`
}

type GroupPage struct {
	Items []Group `json:"items"`
	Next  string  `json:"next,omitempty"`
}

type FieldKind = schema.FieldKind
type FieldConfig = schema.FieldConfig
type Field = schema.Field
type Declaration = schema.Declaration

// Registration identifies the current physical collection and its independent
// optimistic revision. Version is the package's declared schema version.
type Registration struct {
	Namespace    string `json:"namespace"`
	Version      int    `json:"version"`
	CollectionID string `json:"collectionId"`
	Revision     int64  `json:"revision"`
}

type CollectionSchema struct {
	Collection Collection `json:"collection"`
	GroupID    string     `json:"groupId,omitempty"`
	Fields     []Field    `json:"fields"`
}

const (
	FieldInteger        FieldKind = "integer"
	FieldURL            FieldKind = "url"
	FieldDuration       FieldKind = "duration"
	FieldMultiReference FieldKind = "multireference"
	FieldText           FieldKind = "text"
	FieldNumber         FieldKind = "number"
	FieldCheckbox       FieldKind = "checkbox"
	FieldDate           FieldKind = "date"
	FieldReference      FieldKind = "reference"
	FieldLongText       FieldKind = "longtext"
	FieldDateTime       FieldKind = "datetime"
	FieldEmail          FieldKind = "email"
	FieldPhone          FieldKind = "phone"
	FieldSelect         FieldKind = "select"
	FieldMultiSelect    FieldKind = "multiselect"
	FieldCurrency       FieldKind = "currency"
	FieldJSON           FieldKind = "json"
	FieldColor          FieldKind = "color"
	FieldLocation       FieldKind = "location"
	FieldFile           FieldKind = "file"
	FieldMultiFile      FieldKind = "multifile"
)

type FieldType struct {
	Kind    FieldKind `json:"kind"`
	SQLite  string    `json:"sqlite"`
	Options bool      `json:"options"`
}

type RecordValues map[string]json.RawMessage

type Record struct {
	ID       string       `json:"id"`
	Revision int64        `json:"revision"`
	Created  int64        `json:"created"`
	Updated  int64        `json:"updated"`
	Values   RecordValues `json:"values"`
}

type RecordPage struct {
	SchemaRevision int64    `json:"schemaRevision"`
	Items          []Record `json:"items"`
	Next           string   `json:"next,omitempty"`
}

type MutationKind string

type RecordMutation struct {
	Kind     MutationKind `json:"kind"`
	ID       string       `json:"id"`
	Revision int64        `json:"revision,omitempty"`
	Values   RecordValues `json:"values,omitempty"`
}

type RecordMutationResult struct {
	ID     string  `json:"id"`
	Record *Record `json:"record,omitempty"`
}

const (
	InsertRecord MutationKind = "create"
	PatchRecord  MutationKind = "update"
	RemoveRecord MutationKind = "delete"
)

type CollectionMutation struct {
	CollectionID   string           `json:"collectionId"`
	SchemaRevision int64            `json:"schemaRevision"`
	Operations     []RecordMutation `json:"operations"`
}

type CollectionMutationResult struct {
	CollectionID string                 `json:"collectionId"`
	Results      []RecordMutationResult `json:"results"`
}

type Filter struct {
	Op       string          `json:"op"`
	FieldID  string          `json:"fieldId,omitempty"`
	Value    json.RawMessage `json:"value,omitempty"`
	Children []Filter        `json:"children,omitempty"`
}

type SortField struct {
	FieldID    string `json:"fieldId"`
	Descending bool   `json:"descending,omitempty"`
}

type RecordQuery struct {
	SchemaRevision int64       `json:"schemaRevision"`
	Filter         *Filter     `json:"filter,omitempty"`
	Sort           []SortField `json:"sort,omitempty"`
	Fields         []string    `json:"fields,omitempty"`
	After          string      `json:"after,omitempty"`
	Limit          int         `json:"limit"`
	Count          bool        `json:"count,omitempty"`
	Text           string      `json:"text,omitempty"`
}

type QueryResult struct {
	RecordPage
	Total *int64 `json:"total,omitempty"`
}

type IndexSpec = schema.IndexSpec

type IndexCatalog struct {
	SchemaRevision int64       `json:"schemaRevision"`
	Indexes        []IndexSpec `json:"indexes"`
}

type RecordRelation struct {
	CollectionID string               `json:"collectionId"`
	RecordID     string               `json:"recordId"`
	FieldID      string               `json:"fieldId"`
	Position     int                  `json:"position"`
	Target       protocol.ResourceRef `json:"target"`
}

type RelationPage struct {
	Items      []RecordRelation `json:"items"`
	NextOffset *int             `json:"nextOffset,omitempty"`
}

type Expression struct {
	Op      string          `json:"op"`
	FieldID string          `json:"fieldId,omitempty"`
	Value   json.RawMessage `json:"value,omitempty"`
	Args    []Expression    `json:"args,omitempty"`
}

type ComputedSpec struct {
	Direction        string      `json:"direction,omitempty"`
	Expression       *Expression `json:"expression,omitempty"`
	ID               string      `json:"id"`
	Name             string      `json:"name"`
	Kind             string      `json:"kind"`
	Operation        string      `json:"operation,omitempty"`
	SourceCollection string      `json:"sourceCollection,omitempty"`
	RelationField    string      `json:"relationField,omitempty"`
	ValueField       string      `json:"valueField,omitempty"`
}

type ComputedValue struct {
	Definition ComputedSpec    `json:"definition"`
	Valid      bool            `json:"valid"`
	Value      json.RawMessage `json:"value"`
}

type ChangeEvent struct {
	Actor         string   `json:"actor,omitempty"`
	Sequence      int64    `json:"sequence"`
	TransactionID string   `json:"transactionId"`
	CollectionID  string   `json:"collectionId"`
	RecordID      string   `json:"recordId,omitempty"`
	Kind          string   `json:"kind"`
	Revision      int64    `json:"revision"`
	At            int64    `json:"at"`
	Fields        []string `json:"fields,omitempty"`
}

type ChangePage struct {
	PrunedThrough int64         `json:"prunedThrough"`
	ResetRequired bool          `json:"resetRequired"`
	Items         []ChangeEvent `json:"items"`
	Next          int64         `json:"next"`
	More          bool          `json:"more"`
}

type ChangeQuery struct {
	CollectionID string `json:"collectionId,omitempty"`
	RecordID     string `json:"recordId,omitempty"`
	After        int64  `json:"after"`
	Limit        int    `json:"limit"`
}

type SavedQuery struct {
	Filter *Filter     `json:"filter,omitempty"`
	Sort   []SortField `json:"sort,omitempty"`
	Fields []string    `json:"fields"`
	Text   string      `json:"text,omitempty"`
	Count  bool        `json:"count,omitempty"`
}

type ViewSpec struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Kind       string     `json:"kind"`
	Query      SavedQuery `json:"query"`
	GroupField string     `json:"groupField,omitempty"`
	DateField  string     `json:"dateField,omitempty"`
}

type SavedView struct {
	Definition ViewSpec `json:"definition"`
	Valid      bool     `json:"valid"`
}

type ViewCatalog struct {
	SchemaRevision int64       `json:"schemaRevision"`
	Views          []SavedView `json:"views"`
}

// CollectionDependencies is an owner-scoped, bounded summary for destructive-operation previews.
type CollectionDependencies struct {
	Records            int64 `json:"records"`
	IncomingRelations  int64 `json:"incomingRelations"`
	OutgoingRelations  int64 `json:"outgoingRelations"`
	ComputedDependents int64 `json:"computedDependents"`
	Views              int64 `json:"views"`
	Indexes            int64 `json:"indexes"`
}

type MigrationIssue struct {
	RecordID string `json:"recordId"`
	FieldID  string `json:"fieldId"`
	Reason   string `json:"reason"`
}
type SchemaMigrationResult struct {
	Revision     int64                  `json:"revision"`
	Records      int64                  `json:"records"`
	Incompatible int64                  `json:"incompatible"`
	Issues       []MigrationIssue       `json:"issues"`
	Dependencies CollectionDependencies `json:"dependencies"`
	Applied      bool                   `json:"applied"`
}

// Resource-backed providers advertise only capabilities their source implements.
type ProviderMetadata struct {
	ID           string `json:"id"`
	Owner        string `json:"owner"`
	ResourceType string `json:"resourceType"`
	Title        string `json:"title"`
	TitleRU      string `json:"titleRU"`
	Read         bool   `json:"read"`
	Search       bool   `json:"search"`
	Write        bool   `json:"write"`
}
type ProviderRecord struct {
	Ref      protocol.ResourceRef `json:"ref"`
	Title    string               `json:"title"`
	Revision string               `json:"revision,omitempty"`
}

type ProviderQuery struct {
	IDs         []string `json:"ids"`
	Query       string   `json:"query"`
	Limit       int      `json:"limit"`
	SortByTitle bool     `json:"sortByTitle,omitempty"`
}

type ProviderResults struct {
	Items       []ProviderRecord `json:"items"`
	Unavailable []string         `json:"unavailable,omitempty"`
	Truncated   bool             `json:"truncated"`
}
