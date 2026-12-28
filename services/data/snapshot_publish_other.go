//go:build !linux

package data

import (
	"errors"
	"os"
	"path/filepath"
)

func publishSnapshot(stage, target string) (err error) {
	entries, err := os.ReadDir(stage)
	if err != nil {
		return err
	}
	if err := os.Mkdir(target, 0700); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.RemoveAll(target))
		}
	}()
	for _, entry := range entries {
		if err := os.Rename(filepath.Join(stage, entry.Name()), filepath.Join(target, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}
