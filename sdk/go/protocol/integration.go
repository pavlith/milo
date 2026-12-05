package protocol

import (
	"bytes"
	"encoding/json"
)

type Capability struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
}

type CapabilityUse struct {
	Capability
	Operations []string `json:"operations"`
}

type CapabilityOperation struct {
	Name    string `json:"name"`
	Handler string `json:"handler"`
	Action  string `json:"action,omitempty"`
}

type CapabilityProvider struct {
	Capability
	Operations []CapabilityOperation `json:"operations"`
}

type Capabilities struct {
	Provides []CapabilityProvider `json:"provides,omitempty"`
	Requires []CapabilityUse      `json:"requires,omitempty"`
}

type IntegrationRequest struct {
	Capability
	Operation string          `json:"operation"`
	Input     json.RawMessage `json:"input,omitempty"`
}

// IntegrationResult is returned by a provider. The host resolves Action against
// the provider's manifest before a trusted Workbench can dispatch it.
type IntegrationResult struct {
	Value  json.RawMessage `json:"value,omitempty"`
	Action *Reference      `json:"action,omitempty"`
}

func ValidObject(input json.RawMessage) bool {
	input = bytes.TrimSpace(input)
	return len(input) > 0 && len(input) <= MaxDataRequest && input[0] == '{' && json.Valid(input)
}
