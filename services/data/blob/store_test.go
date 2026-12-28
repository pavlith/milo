package blob

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestStagingDoesNotBlockReadersOrPublishAfterShutdown(t *testing.T) {
	content := strings.Repeat("x", 768<<10)
	meta := Metadata{ID: "model.bin", MIME: "application/octet-stream", Size: int64(len(content)), SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(content)))}
	var store Store
	if err := store.Register("audio", meta); err != nil {
		t.Fatal(err)
	}
	if err := store.Start(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	err := store.Put(t.Context(), meta, strings.NewReader(content), func(*float64) error {
		if _, err := store.Stat(meta.ID); !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		return store.Stop()
	})
	if !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}
