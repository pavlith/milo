package plugins

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/action"
	"github.com/pavlith/milo/services/data"
)

const (
	maxManifest = 64 << 10
	maxFrontend = 2 << 20 // Keep in sync with build/plugins/manifest.mjs.
	maxPackage  = 64 << 20
	maxFiles    = 512
)

var (
	identifier  = regexp.MustCompile(`^[a-z][a-z0-9-]*(\.[a-z][a-z0-9-]*)+$`)
	version     = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[a-zA-Z0-9-]+(\.[a-zA-Z0-9-]+)*)?$`)
	permissions = []string{"action.register", "action.invoke", "search.register", "logger.write", "notify.publish", "settings.theme", "task.run", "data.query", dataapi.ReadMethod, dataapi.WriteMethod, dataapi.SchemaPermission, fileSaveGrant, browserOpenGrant, linkMetadataGrant, integrationCall, integrationProvide}
)

func owns(owner, id string) bool {
	return len(id) <= 128 && identifier.MatchString(id) && strings.HasPrefix(id, owner+".")
}

func packagePath(name string) bool {
	return name != "." && fs.ValidPath(name) && !strings.ContainsAny(name, "\\:\x00")
}

func readBounded(root *os.Root, name string, limit int64) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, fmt.Errorf("cannot read package file %s: %w", name, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("package file must be a regular file: %s", name)
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err = file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("invalid file %s", name)
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("file too large: %s", name)
	}
	return data, err
}

func readPackage(dir, platform string) (protocol.Manifest, error) {
	var manifest protocol.Manifest
	root, err := os.OpenRoot(dir)
	if err != nil {
		return manifest, err
	}
	defer root.Close()
	data, err := readBounded(root, "manifest.json", maxManifest)
	if err != nil {
		return manifest, fmt.Errorf("select the built package directory containing manifest.json: %w", err)
	}
	if err = protocol.Decode(data, &manifest); err != nil {
		return manifest, fmt.Errorf("invalid manifest: %w", err)
	}
	if err = loadDictionaries(&manifest, func(name string) ([]byte, error) {
		return readPackageDictionary(root, name)
	}); err != nil {
		return manifest, err
	}
	if err = validateManifest(manifest, platform); err != nil {
		return manifest, err
	}
	for _, name := range manifest.Entrypoints.Backend {
		info, err := root.Lstat(name)
		if err != nil {
			return manifest, fmt.Errorf("cannot read backend %s: %w (select the built package, not the source directory)", name, err)
		}
		if !info.Mode().IsRegular() {
			return manifest, fmt.Errorf("backend must be a regular file, not a symlink or directory: %s", name)
		}
		if info.Mode().Perm()&0111 == 0 {
			return manifest, fmt.Errorf("backend has no execute permission: %s (rebuild the package)", name)
		}
	}
	if name := manifest.Entrypoints.Frontend; name != "" {
		// Discovery only needs entrypoint metadata. The Workbench document
		// call bounds and reads the HTML for the active session.
		info, err := root.Lstat(name)
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxFrontend {
			return manifest, fmt.Errorf("invalid frontend entrypoint: %s", name)
		}
	}
	return manifest, nil
}

func validateManifest(m protocol.Manifest, platform string) error {
	if platform != "linux-amd64" && platform != "linux-arm64" {
		return &protocol.Error{Code: protocol.Incompatible, Message: "plugins require Linux amd64 or arm64"}
	}

	backend := m.Entrypoints.Backend[platform]
	if m.Entrypoints.Host != "" && (!identifier.MatchString(m.Entrypoints.Host) || len(m.Entrypoints.Host) > 90 || len(m.Entrypoints.Backend) != 0 || m.Entrypoints.Frontend == "") {
		return &protocol.Error{Code: protocol.Incompatible, Message: "invalid host plugin entrypoint"}
	}
	frontend := m.Entrypoints.Frontend
	for target, name := range m.Entrypoints.Backend {
		if (target != "linux-amd64" && target != "linux-arm64") || !packagePath(name) {
			return fmt.Errorf("invalid backend entrypoint for %s", target)
		}
	}
	if len(m.Entrypoints.Backend) != 0 && backend == "" {
		return &protocol.Error{Code: protocol.Incompatible, Message: "no backend for this platform"}
	}
	if frontend != "" && (!packagePath(frontend) || path.Ext(frontend) != ".html") {
		return errors.New("frontend entrypoint must be a relative HTML file")
	}
	if frontend == "" && backend == "" {
		return errors.New("plugin needs an entrypoint")
	}

	return validateContributions(m, backend != "" || m.Entrypoints.Host != "", frontend != "")
}

func validContributionIcon(icon string) bool {
	return slices.Contains([]string{"", "box", "file", "search", "terminal", "mail", "users", "folder", "tasks", "contact", "building", "table"}, icon)
}

func validateContributions(m protocol.Manifest, backend, frontend bool) error {
	if len(m.ID) > 90 || !identifier.MatchString(m.ID) || strings.HasPrefix(m.ID, "milo.") ||
		len(m.Version) > 64 || !version.MatchString(m.Version) || strings.TrimSpace(m.Name) == "" || len(m.Name) > 100 || len(m.Description) > 500 {
		return errors.New("invalid plugin identity, version or name")
	}
	if m.APIVersion != protocol.Version {
		return &protocol.Error{Code: protocol.Incompatible, Message: "incompatible plugin API version"}
	}
	if err := validateTranslation(m, m.NameKey, 100); err != nil {
		return err
	}
	if err := validateTranslation(m, m.DescriptionKey, 500); err != nil {
		return err
	}
	grants := make(map[string]bool)
	for _, grant := range m.Permissions {
		if !slices.Contains(permissions, grant) || grants[grant] {
			return fmt.Errorf("unknown or duplicate permission: %s", grant)
		}
		grants[grant] = true
	}

	if len(m.DataSchemas) > 0 {
		if !grants[dataapi.SchemaPermission] || !grants[dataapi.ReadMethod] {
			return errors.New("dataSchemas requires data.store.schema and data.store.read")
		}
		if err := data.ValidatePluginSchemas(m.DataSchemas); err != nil {
			return fmt.Errorf("invalid dataSchemas: %w", err)
		}
	}
	if grants["data.query"] && !backend {
		return errors.New("data.query requires a backend")
	}

	if err := validateCapabilities(m, grants, backend); err != nil {
		return err
	}

	if err := validateFileSources(m, grants, backend, frontend); err != nil {
		return err
	}

	c := m.Contributes
	seen := make(map[string]bool)
	check := func(e protocol.Entry, titleRequired bool) error {
		if len(seen) >= 100 || !owns(m.ID, e.ID) || seen[e.ID] || len(e.Title) > 160 || len(e.Description) > 500 ||
			(titleRequired && strings.TrimSpace(e.Title) == "") || e.Order < -10000 || e.Order > 10000 ||
			!validContributionIcon(e.Icon) {
			return fmt.Errorf("invalid or duplicate contribution: %s", e.ID)
		}
		if err := validateTranslation(m, e.TitleKey, 160); err != nil {
			return err
		}
		if err := validateTranslation(m, e.DescriptionKey, 500); err != nil {
			return err
		}
		seen[e.ID] = true
		return nil
	}
	activities := make(map[string]bool)
	for _, item := range c.Activities {
		if err := check(item, true); err != nil {
			return err
		}
		activities[item.ID] = true
	}
	editors := make(map[string]protocol.Editor)
	for _, item := range c.Editors {
		if err := check(item.Entry, true); err != nil {
			return err
		}
		editors[item.ID] = item
	}
	dialogs := make(map[string]protocol.Dialog)
	for _, item := range c.Dialogs {
		if err := check(item.Entry, true); err != nil {
			return err
		}
		if item.ReuseEditor != "" && (!item.Resource || !editors[item.ReuseEditor].Resource) {
			return fmt.Errorf("dialog reuse requires an owned resource editor: %s", item.ID)
		}
		dialogs[item.ID] = item
	}
	actions := make(map[string]protocol.Action)
	for _, item := range c.Actions {
		if err := check(item.Entry, true); err != nil {
			return err
		}
		editor, owned := editors[item.Editor]
		dialog, ownDialog := dialogs[item.Dialog]
		if !grants["action.register"] || (item.Editor == "" && item.Dialog == "" && !backend) ||
			(item.Dialog != "" && (!ownDialog || item.Editor != "" || item.AcceptsArguments != dialog.Resource)) ||
			(item.Editor != "" && (!owned || item.AcceptsArguments != editor.Resource)) ||
			(item.Activity != "" && (item.Editor == "" || !activities[item.Activity])) ||
			(item.EditorPlacement != "" && (item.EditorPlacement != "beside" || !editor.Resource)) {
			return fmt.Errorf("action requires a grant and a backend or owned surface: %s", item.ID)
		}
		if item.AgentTool != "" && (item.Editor != "" || item.Dialog != "" || strings.TrimSpace(item.AgentTool) == "" || len(item.AgentTool) > 512) {
			return fmt.Errorf("invalid agent tool: %s", item.ID)
		}
		actions[item.ID] = item
	}
	views := make(map[string]protocol.View)
	for _, item := range c.Views {
		if err := check(item.Entry, true); err != nil {
			return err
		}
		if (item.Region != "primary" || !activities[item.Activity]) &&
			(item.Region != "secondary" || item.Activity != "" || item.Movable) {
			return fmt.Errorf("invalid view placement: %s", item.ID)
		}
		if item.Retention != "" && item.Retention != "persistent" && item.Retention != "recreatable" {
			return fmt.Errorf("invalid view retention: %s", item.ID)
		}
		if item.Navigation != nil && item.Retention == "recreatable" {
			return fmt.Errorf("navigation view cannot declare recreatable retention: %s", item.ID)
		}
		views[item.ID] = item
		if nav := item.Navigation; nav != nil {
			definition := actions[nav.Action]
			var args map[string]string
			if nav.Resource != "" {
				args = map[string]string{"resource": nav.Resource}
			}
			if item.Region != "primary" || item.Movable || definition.Editor == "" ||
				!action.ValidArguments(args) || !validEditorArguments(definition.AcceptsArguments, args) {
				return fmt.Errorf("invalid navigation action or resource: %s", item.ID)
			}
		}
	}
	if !frontend && len(c.Dialogs)+len(c.Editors)+len(c.Views)+len(c.Panels)+len(c.StatusItems)+len(c.SettingsPages) > 0 {
		return errors.New("UI contributions require a frontend")
	}
	for _, items := range [][]protocol.Entry{c.Panels, c.StatusItems, c.SettingsPages} {
		for _, item := range items {
			if err := check(item, true); err != nil {
				return err
			}
		}
	}
	for _, page := range c.SettingsPages {
		if page.SettingsSections == nil {
			continue
		}
		if len(*page.SettingsSections) > 32 {
			return fmt.Errorf("too many settings sections: %s", page.ID)
		}
		seen := map[string]bool{}
		for _, section := range *page.SettingsSections {
			if seen[section.ID] || len(section.ID) > 64 || !identifier.MatchString("settings."+section.ID) ||
				strings.TrimSpace(section.Title) == "" || len(section.Title) > 160 {
				return fmt.Errorf("invalid settings section: %s", page.ID)
			}
			seen[section.ID] = true
			if err := validateTranslation(m, section.TitleKey, 160); err != nil {
				return err
			}
		}
	}
	for _, item := range c.HeaderActions {
		if err := check(item.Entry, true); err != nil {
			return err
		}
		if actions[item.Action].ID == "" {
			return fmt.Errorf("invalid header action reference: %s", item.Action)
		}
	}
	for _, item := range c.SidebarActions {
		if err := check(item.Entry, false); err != nil {
			return err
		}
		view, hasView := views[item.Target]
		definition := actions[item.Action]
		if !(activities[item.Target] || hasView) || definition.ID == "" ||
			!action.ValidArguments(item.Args) ||
			((definition.Editor != "" || definition.Dialog != "") && !validEditorArguments(definition.AcceptsArguments, item.Args)) ||
			(!definition.AcceptsArguments && len(item.Args) != 0) ||
			!slices.Contains([]string{"header", "create", "overflow", "inline"}, item.Placement) ||
			(item.Placement == "inline" && view.Navigation == nil) ||
			!slices.Contains([]string{"", "always", "hover-focus"}, item.Visibility) ||
			(item.Visibility == "hover-focus" && item.Placement != "header" && item.Placement != "inline") {
			return fmt.Errorf("invalid sidebar action: %s", item.ID)
		}
	}
	for _, item := range c.SearchProviders {
		if err := check(item.Entry, true); err != nil {
			return err
		}
		if !grants["search.register"] || !backend || (item.Scope != "" && !owns(m.ID, item.Scope)) {
			return fmt.Errorf("invalid search provider or missing grant: %s", item.ID)
		}
	}
	parents := map[string]string{
		"milo.workbench.file": "section", "milo.workbench.edit": "section",
		"milo.workbench.view": "section", "milo.workbench.help": "section",
	}
	// A parent must precede its children in the manifest, which also excludes cycles.
	for _, item := range c.Menus {
		if err := check(item.Entry, item.Kind != "separator" && item.Kind != "group" && item.Kind != "item"); err != nil {
			return err
		}
		switch item.Kind {
		case "section":
			if item.Parent != "" || item.Action != "" {
				return errors.New("a menu section cannot have a parent or action")
			}
		case "group", "submenu", "separator", "item":
			parent := parents[item.Parent]
			if !slices.Contains([]string{"section", "group", "submenu"}, parent) ||
				(item.Kind == "item" && actions[item.Action].ID == "") || (item.Kind != "item" && item.Action != "") {
				return fmt.Errorf("invalid menu parent or action: %s", item.ID)
			}
		default:
			return fmt.Errorf("invalid menu kind: %s", item.Kind)
		}
		parents[item.ID] = item.Kind
	}
	return nil
}

func copyPackage(source, destination string) error {
	info, err := os.Lstat(source)
	if err != nil || !info.IsDir() {
		return errors.New("choose a local package directory")
	}
	src, err := os.OpenRoot(source)
	if err != nil {
		return err
	}
	defer src.Close()
	var files int
	var remaining int64 = maxPackage
	return fs.WalkDir(src.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || name == "." {
			return err
		}
		files++
		if files > maxFiles || !packagePath(name) {
			return errors.New("package contains too many entries or an invalid path")
		}
		target := filepath.Join(destination, filepath.FromSlash(name))
		if entry.IsDir() {
			return os.Mkdir(target, 0700)
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("package must contain regular files and directories: %s", name)
		}
		data, err := readBounded(src, name, remaining)
		if err != nil {
			return err
		}
		remaining -= int64(len(data))
		info, err := entry.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0600|info.Mode().Perm()&0100)
	})
}

func currentPlatform() string { return runtime.GOOS + "-" + runtime.GOARCH }
