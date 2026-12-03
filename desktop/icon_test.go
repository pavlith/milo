package desktop

import (
	"bytes"
	"image/png"
	"testing"
)

func TestEmbeddedAppIcon(t *testing.T) {
	cfg, err := png.DecodeConfig(bytes.NewReader(appIcon))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 256 || cfg.Height != 256 {
		t.Fatalf("unexpected icon dimensions: %dx%d", cfg.Width, cfg.Height)
	}
	if _, err := png.Decode(bytes.NewReader(appIcon)); err != nil {
		t.Fatal(err)
	}
}
