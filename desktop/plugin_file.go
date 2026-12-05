package desktop

import (
	"context"
	"io"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (h *Host) savePluginFile(ctx context.Context, name string, write func(io.Writer) error) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	dialog := application.Get().Dialog.SaveFile().SetFilename(name)
	if h.window != nil {
		dialog.AttachToWindow(h.window)
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil || path == "" {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".milo-export-*")
	if err != nil {
		return false, err
	}
	defer os.Remove(file.Name())
	if err := write(file); err != nil {
		_ = file.Close()
		return false, err
	}
	if err := file.Close(); err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return false, err
	}
	return true, nil
}
