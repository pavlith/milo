// Package protocol defines the Milo plugin wire contract for API version 1.
package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/pavlith/milo/sdk/go/data/schema"
	"io"
)

const (
	Version          = "1"
	MaxMessage       = 256 << 10
	Incompatible     = -32001
	PermissionDenied = -32002
	Unavailable      = -32003
	Cancelled        = -32800
	InvalidArguments = -32602
	Internal         = -32603
)

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }

func Decode(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return errors.New("unexpected trailing JSON")
	}
	return nil
}

type Init struct {
	APIVersion  string   `json:"apiVersion"`
	ID          string   `json:"id"`
	Session     string   `json:"session"`
	DataDir     string   `json:"dataDir"`
	Permissions []string `json:"permissions"`
}

type Ready struct {
	APIVersion string `json:"apiVersion"`
	Session    string `json:"session"`
}

type Entry struct {
	ID               string             `json:"id"`
	Title            string             `json:"title"`
	TitleKey         string             `json:"titleKey,omitempty"`
	Description      string             `json:"description,omitempty"`
	DescriptionKey   string             `json:"descriptionKey,omitempty"`
	Icon             string             `json:"icon,omitempty"`
	Order            int                `json:"order,omitempty"`
	SettingsSections *[]SettingsSection `json:"settingsSections,omitempty"`
}

// SettingsSection names a destination within a plugin settings page.
type SettingsSection struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	TitleKey string `json:"titleKey,omitempty"`
}

type Action struct {
	Entry
	EditorPlacement  string `json:"editorPlacement,omitempty"`
	Editor           string `json:"editor,omitempty"`
	Activity         string `json:"activity,omitempty"`
	Dialog           string `json:"dialog,omitempty"`
	AcceptsArguments bool   `json:"acceptsArguments,omitempty"`
	AgentTool        string `json:"agentTool,omitempty"`
}

type SearchProvider struct {
	Entry
	Scope string `json:"scope,omitempty"`
}

type View struct {
	Entry
	Region     string          `json:"region"`
	Activity   string          `json:"activity,omitempty"`
	Movable    bool            `json:"movable,omitempty"`
	Retention  string          `json:"retention,omitempty"`
	Navigation *ViewNavigation `json:"navigation,omitempty"`
}

type ViewNavigation struct {
	Action   string `json:"action"`
	Resource string `json:"resource,omitempty"`
}

type Editor struct {
	Entry
	Resource bool `json:"resource,omitempty"`
}

type Dialog struct {
	Entry
	Resource    bool   `json:"resource,omitempty"`
	Compact     bool   `json:"compact,omitempty"`
	ReuseEditor string `json:"reuseEditor,omitempty"`
}

type Menu struct {
	Entry
	Kind   string `json:"kind"`
	Parent string `json:"parent,omitempty"`
	Action string `json:"action,omitempty"`
}

type HeaderAction struct {
	Entry
	Action string `json:"action"`
}

type SidebarAction struct {
	Entry
	Target      string            `json:"target"`
	Action      string            `json:"action"`
	Args        map[string]string `json:"args,omitempty"`
	Placement   string            `json:"placement"`
	Visibility  string            `json:"visibility,omitempty"`
	Destructive bool              `json:"destructive,omitempty"`
}

type Contributions struct {
	Activities      []Entry          `json:"activities,omitempty"`
	Views           []View           `json:"views,omitempty"`
	Dialogs         []Dialog         `json:"dialogs,omitempty"`
	Editors         []Editor         `json:"editors,omitempty"`
	Menus           []Menu           `json:"menus,omitempty"`
	SidebarActions  []SidebarAction  `json:"sidebarActions,omitempty"`
	HeaderActions   []HeaderAction   `json:"headerActions,omitempty"`
	Panels          []Entry          `json:"panels,omitempty"`
	SettingsPages   []Entry          `json:"settingsPages,omitempty"`
	StatusItems     []Entry          `json:"statusItems,omitempty"`
	Actions         []Action         `json:"actions,omitempty"`
	SearchProviders []SearchProvider `json:"searchProviders,omitempty"`
}

type EntryPoints struct {
	Host     string            `json:"host,omitempty"`
	Backend  map[string]string `json:"backend,omitempty"`
	Frontend string            `json:"frontend,omitempty"`
}

type Manifest struct {
	DataSchemas    []schema.Declaration `json:"dataSchemas,omitempty"`
	ID             string               `json:"id"`
	Name           string               `json:"name"`
	NameKey        string               `json:"nameKey,omitempty"`
	Description    string               `json:"description,omitempty"`
	DescriptionKey string               `json:"descriptionKey,omitempty"`
	Localization   map[string]string    `json:"localization,omitempty"`
	Dictionaries   Dictionaries         `json:"-"`
	Version        string               `json:"version"`
	APIVersion     string               `json:"apiVersion"`
	Entrypoints    EntryPoints          `json:"entrypoints"`
	Permissions    []string             `json:"permissions"`
	Contributes    Contributions        `json:"contributes"`
	Capabilities   *Capabilities        `json:"capabilities,omitempty"`
	FileSources    []FileSource         `json:"fileSources,omitempty"`
}

const (
	MaxDataRequest = 16 << 10
	MaxDataReply   = 64 << 10
)

// DataRequest addresses an owner-scoped, read-only plugin operation.
// Input must be a JSON object; individual handlers validate its fields.
type DataRequest struct {
	ID    string          `json:"id"`
	Input json.RawMessage `json:"input"`
}

func (r DataRequest) Valid() bool {
	return len(r.ID) > 0 && len(r.ID) <= 128 && ValidObject(r.Input)
}

type Reference struct {
	ID   string            `json:"id"`
	Args map[string]string `json:"args,omitempty"`
}

type Query struct {
	ID    string `json:"id"`
	Query string `json:"query"`
	Limit int    `json:"limit"`
}

// MessageRef selects a package-owned translation and supplies positional parameters.
type MessageRef struct {
	Key  string   `json:"key"`
	Args []string `json:"args,omitempty"`
}

type Result struct {
	ID                 string      `json:"id"`
	Title              string      `json:"title"`
	Description        string      `json:"description,omitempty"`
	Resource           string      `json:"resource,omitempty"`
	Icon               string      `json:"icon,omitempty"`
	Action             *Reference  `json:"action,omitempty"`
	TitleMessage       *MessageRef `json:"titleMessage,omitempty"`
	DescriptionMessage *MessageRef `json:"descriptionMessage,omitempty"`
}

type Log struct {
	Level   string `json:"level"`
	Message string `json:"message"`
}

type Notification struct {
	Severity           string      `json:"severity"`
	Title              string      `json:"title"`
	Description        string      `json:"description,omitempty"`
	Actions            []Reference `json:"actions,omitempty"`
	TitleMessage       *MessageRef `json:"titleMessage,omitempty"`
	DescriptionMessage *MessageRef `json:"descriptionMessage,omitempty"`
}

type Task struct {
	ID           string      `json:"id"`
	Title        string      `json:"title"`
	TitleMessage *MessageRef `json:"titleMessage,omitempty"`
}
