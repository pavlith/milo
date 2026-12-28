package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// LinkedBackend is supplied by the trusted host composition. An installed
// package can select only the backend registered for its exact identity.
type LinkedBackend struct {
	Entrypoint string
	Backend    func() milo.Handler
}

func (h *Host) readPackage(dir, platform string) (protocol.Manifest, error) {
	m, err := readPackage(dir, platform)
	if err != nil {
		return m, err
	}
	linked, ok := h.services.Linked[m.ID]
	if ok && (linked.Backend == nil || linked.Entrypoint == "") || linked.Entrypoint != m.Entrypoints.Host {
		return m, &protocol.Error{Code: protocol.Incompatible, Message: "unsupported host plugin entrypoint"}
	}
	return m, nil
}

// BundleInfo describes a trusted plugin shipped with the application.
type BundleInfo struct {
	Description string   `json:"description"`
	Platforms   []string `json:"platforms"`
}

// Bundle registers a fresh SDK handler for each activation. Callbacks must
// honor cancellation. Bundled code runs with the trust of the application.
type Bundle struct {
	Manifest protocol.Manifest
	Locales  fs.FS
	BundleInfo
	Backend func() milo.Handler
}

var errBundledOnly = errors.New("this host uses bundled plugins; packages are managed with the APK")

func NewBundled(data string, services Services, changed func(), bundles ...Bundle) (*Host, error) {
	return newBundled(data, services, changed, currentPlatform(), bundles)
}

func newBundled(data string, services Services, changed func(), platform string, bundles []Bundle) (*Host, error) {
	h := New(data, services, changed)
	h.platform = platform
	h.bundles = make(map[string]Bundle, len(bundles))
	for _, bundle := range bundles {
		m := bundle.Manifest
		c := m.Contributes
		if bundle.Backend == nil || len(bundle.Platforms) == 0 ||
			(strings.TrimSpace(bundle.Description) == "" && strings.TrimSpace(m.Description) == "") ||
			m.Entrypoints.Host != "" || len(m.Entrypoints.Backend) != 0 || m.Entrypoints.Frontend != "" ||
			len(c.Activities)+len(c.Views)+len(c.Menus)+len(c.Panels)+len(c.StatusItems) != 0 {
			return nil, fmt.Errorf("invalid bundled plugin or unsupported contribution: %s", m.ID)
		}
		seen := make(map[string]bool)
		for _, target := range bundle.Platforms {
			if !slices.Contains([]string{"android-arm64", "android-arm", "android-amd64", "android-386"}, target) || seen[target] {
				return nil, fmt.Errorf("invalid bundled plugin platform: %s", target)
			}
			seen[target] = true
		}
		if err := readBundledDictionaries(&m, bundle.Locales); err != nil {
			return nil, fmt.Errorf("bundled plugin %s: %w", m.ID, err)
		}
		bundle.Manifest = m
		if err := validateContributions(m, true, true); err != nil {
			return nil, fmt.Errorf("bundled plugin %s: %w", m.ID, err)
		}
		if _, exists := h.bundles[m.ID]; exists {
			return nil, fmt.Errorf("duplicate bundled plugin: %s", m.ID)
		}
		h.bundles[m.ID] = bundle
	}
	return h, nil
}

func (h *Host) newBundledBackend(a *session, init protocol.Init, bundle Bundle) (*bundledBackend, error) {
	handler := bundle.Backend()
	if caps := a.Manifest.Capabilities; caps != nil {
		for _, provider := range caps.Provides {
			for _, operation := range provider.Operations {
				if handler.Integrations[operation.Handler] == nil {
					return nil, fmt.Errorf("missing bundled integration handler: %s", operation.Handler)
				}
			}
		}
	}
	for _, item := range a.Manifest.Contributes.Actions {
		if item.Editor == "" && item.Dialog == "" && handler.Actions[item.ID] == nil {
			return nil, fmt.Errorf("missing bundled action handler: %s", item.ID)
		}
	}
	for _, item := range a.Manifest.Contributes.SearchProviders {
		if handler.Search[item.ID] == nil {
			return nil, fmt.Errorf("missing bundled search handler: %s", item.ID)
		}
	}
	client := milo.NewClient(func(ctx context.Context, method string, params, result any) error {
		request, err := json.Marshal(params)
		if err != nil {
			return err
		}
		value, failure := h.call(ctx, a, false, method, request)
		if failure != nil {
			return failure
		}
		if result == nil {
			return nil
		}
		// The SDK expects scalar replies from the shared host contracts.
		response, err := json.Marshal(value)
		if err != nil {
			return err
		}
		return protocol.Decode(response, result)
	})
	init.Permissions = slices.Clone(init.Permissions)
	return &bundledBackend{handler: handler, client: client, init: init}, nil
}

// Open each directory beneath the previous root, rejecting symlinked owner
// directories before handing a private path to trusted plugin code.
func (h *Host) bundledDataDir(id string) (string, error) {
	base := filepath.Dir(filepath.Dir(h.data))
	if !filepath.IsAbs(base) || base == string(filepath.Separator) {
		return "", errors.New("plugin-private storage is unavailable")
	}
	if err := os.MkdirAll(base, 0700); err != nil {
		return "", err
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return "", err
	}
	defer root.Close()
	dir := filepath.Join("plugins", "data", id)
	for _, name := range []string{"plugins", filepath.Dir(dir), dir} {
		if err := root.Mkdir(name, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return "", err
		}
		info, err := root.Lstat(name)
		if err != nil || !info.IsDir() {
			return "", errors.New("invalid plugin-private directory")
		}
	}
	return filepath.Join(base, dir), nil
}

type bundledBackend struct {
	handler milo.Handler
	client  *milo.Client
	init    protocol.Init
	started bool
}

func (b *bundledBackend) available() bool { return true }

func (b *bundledBackend) activate(ctx context.Context) error {
	b.started = true
	if b.handler.Activate != nil {
		return b.handler.Activate(ctx, b.client, b.init)
	}
	return nil
}

func (b *bundledBackend) stop(ctx context.Context) {
	if b.started && b.handler.Deactivate != nil {
		_ = b.handler.Deactivate(ctx)
	}
}

func (b *bundledBackend) invoke(ctx context.Context, ref protocol.Reference) error {
	if run := b.handler.Actions[ref.ID]; run != nil {
		return run(ctx, maps.Clone(ref.Args))
	}
	return unavailable()
}

func (b *bundledBackend) query(ctx context.Context, query protocol.Query) ([]protocol.Result, error) {
	return b.handler.Search[query.ID](ctx, query)
}

func (b *bundledBackend) runTask(ctx context.Context, task protocol.Task) error {
	if run := b.handler.Tasks[task.ID]; run != nil {
		return run(ctx)
	}
	return unavailable()
}

func (b *bundledBackend) queryData(ctx context.Context, req protocol.DataRequest) (json.RawMessage, error) {
	return b.handler.QueryData(ctx, b.init.ID, req)
}

func (b *bundledBackend) integration(ctx context.Context, req protocol.DataRequest) (protocol.IntegrationResult, error) {
	return b.handler.InvokeIntegration(ctx, b.init.ID, req)
}
