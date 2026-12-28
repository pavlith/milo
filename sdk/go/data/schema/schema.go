// Package schema defines the shared declarations used by manifests and the Data SDK.
package schema

import "encoding/json"

type FieldKind string

type FieldConfig struct {
	OptionLabels  map[string]string `json:"optionLabels,omitempty"`
	Currency      string            `json:"currency,omitempty"`
	Precision     int               `json:"precision,omitempty"`
	AllowedOwners []string          `json:"allowedOwners,omitempty"`
	AllowedTypes  []string          `json:"allowedTypes,omitempty"`
	Default       json.RawMessage   `json:"default,omitempty"`
}

type Field struct {
	Config   FieldConfig `json:"config,omitempty"`
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Kind     FieldKind   `json:"kind"`
	Required bool        `json:"required"`
	Options  []string    `json:"options,omitempty"`
}

type IndexSpec struct {
	ID     string   `json:"id"`
	Kind   string   `json:"kind"`
	Fields []string `json:"fields"`
}

// Declaration describes one named collection within its declaring plugin.
type Declaration struct {
	Namespace string      `json:"namespace"`
	Version   int         `json:"version"`
	Name      string      `json:"name"`
	Fields    []Field     `json:"fields"`
	Indexes   []IndexSpec `json:"indexes,omitempty"`
}
