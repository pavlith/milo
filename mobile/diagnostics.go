// Package mobile contains the bounded M01 diagnostic service.
// It is independent of Wails so the storage and event contracts can be tested.
package mobile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

type Info struct {
	Version      string `json:"version"`
	OS           string `json:"os"`
	Arch         string `json:"arch"`
	StorageOK    bool   `json:"storageOK"`
	StorageError string `json:"storageError,omitempty"`
}

type Service struct {
	version     string
	storagePath func() string
	emit        func(string)
}

func NewService(version string, storagePath func() string, emit func(string)) *Service {
	return &Service{version: version, storagePath: storagePath, emit: emit}
}

// Probe returns real runtime information and checks an app-private file.
func (s *Service) Probe() Info {
	info := Info{Version: s.version, OS: runtime.GOOS, Arch: runtime.GOARCH}
	if s.storagePath == nil {
		info.StorageError = "private storage is unavailable"
		return info
	}
	if err := checkStorage(s.storagePath()); err != nil {
		info.StorageError = err.Error()
		return info
	}
	info.StorageOK = true
	return info
}

// EmitProbe sends a caller-supplied correlation ID through the native event bus.
func (s *Service) EmitProbe(nonce string) error {
	if len(nonce) == 0 || len(nonce) > 128 {
		return errors.New("invalid mobile probe identifier")
	}
	if s.emit == nil {
		return errors.New("native event emitter is unavailable")
	}
	s.emit(nonce)
	return nil
}

func checkStorage(root string) (result error) {
	if root == "" || !filepath.IsAbs(root) {
		return errors.New("app-private storage path is unavailable")
	}
	f, err := os.CreateTemp(root, ".milo-probe-*")
	if err != nil {
		return fmt.Errorf("create private test file: %w", err)
	}
	defer func() {
		if err := os.Remove(f.Name()); err != nil {
			result = errors.Join(result, fmt.Errorf("remove private test file: %w", err))
		}
	}()
	const payload = "milo-mobile-m01"
	_, writeErr := f.WriteString(payload)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return fmt.Errorf("write private test file: %w", err)
	}
	got, err := os.ReadFile(f.Name())
	if err != nil {
		return fmt.Errorf("read private test file: %w", err)
	}
	if string(got) != payload {
		return errors.New("private storage round trip did not match")
	}
	return nil
}
