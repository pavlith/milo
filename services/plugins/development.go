package plugins

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// UseDevelopmentPackages configures a launch-scoped catalog before the module
// starts. The installed package tree and plugin data stay in their usual paths.
func (h *Host) UseDevelopmentPackages(root string) error {
	if !strings.HasPrefix(h.platform, "linux-") || h.bundles != nil || !filepath.IsAbs(root) {
		return errors.New("development packages require a local Linux package directory")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	packages := make(map[string]string, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		manifest, err := h.readPackage(dir, h.platform)
		if err != nil {
			return fmt.Errorf("load development package %s: %w", entry.Name(), err)
		}
		if _, exists := packages[manifest.ID]; exists {
			return fmt.Errorf("duplicate development package %s", manifest.ID)
		}
		packages[manifest.ID] = dir
	}
	if len(packages) == 0 {
		return errors.New("no development packages found")
	}
	h.developmentPackages = packages
	return nil
}

func (h *Host) activateDevelopmentPackages(ctx context.Context) error {
	for _, id := range slices.Sorted(maps.Keys(h.developmentPackages)) {
		activation, err := h.prepare(ctx, id)
		if err == nil {
			err = h.commit(ctx, id, activation.Session)
		}
		if err != nil {
			return fmt.Errorf("activate development package %s: %w", id, err)
		}
	}
	return nil
}
