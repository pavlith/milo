package plugins

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Move the installed packages and owner data together. Neither tree is
// merged or overwritten when both already exist.
func movePluginStorage(destination string) error {
	previous := filepath.Join(filepath.Dir(destination), "extensions")
	info, err := os.Lstat(previous)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("old plugin storage is not a directory: %s", previous)
	}
	if _, err := os.Lstat(destination); err == nil {
		return fmt.Errorf("both plugin storage directories exist: %s and %s", previous, destination)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Rename(previous, destination); err != nil {
		// A second Milo process can complete the same move first.
		if errors.Is(err, os.ErrNotExist) {
			if current, check := os.Lstat(destination); check == nil && current.IsDir() {
				return nil
			}
		}
		return fmt.Errorf("move plugin storage: %w", err)
	}
	return nil
}
