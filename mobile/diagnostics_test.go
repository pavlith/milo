package mobile

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestProbePrivateStorage(t *testing.T) {
	root := t.TempDir()
	s := NewService("0.0.1", func() string { return root }, nil)
	info := s.Probe()
	if !info.StorageOK || info.StorageError != "" || info.Version != "0.0.1" || info.OS != runtime.GOOS || info.Arch != runtime.GOARCH {
		t.Fatalf("unexpected probe: %+v", info)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("probe left files behind: %v, %v", entries, err)
	}
}

func TestProbeStorageFailure(t *testing.T) {
	for _, path := range []string{"", "relative", filepath.Join(t.TempDir(), "missing")} {
		s := NewService("0.0.1", func() string { return path }, nil)
		if info := s.Probe(); info.StorageOK || info.StorageError == "" {
			t.Fatalf("expected storage failure for %q: %+v", path, info)
		}
	}
}

func TestEmitProbe(t *testing.T) {
	var got string
	s := NewService("0.0.1", nil, func(nonce string) { got = nonce })
	if err := s.EmitProbe("test-id"); err != nil || got != "test-id" {
		t.Fatalf("event not forwarded: %q, %v", got, err)
	}
	for _, nonce := range []string{"", strings.Repeat("x", 129)} {
		if err := s.EmitProbe(nonce); err == nil {
			t.Fatal("invalid identifier accepted")
		}
	}
	if got != "test-id" {
		t.Fatal("invalid identifier emitted")
	}
	if err := NewService("0.0.1", nil, nil).EmitProbe("valid"); err == nil {
		t.Fatal("missing emitter accepted")
	}
}
