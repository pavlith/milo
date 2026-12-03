package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"

	"github.com/pavlith/milo/app"
)

//go:embed frontend/package.json
var productMetadata []byte

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		var product struct {
			Version string `json:"version"`
		}
		if err := json.Unmarshal(productMetadata, &product); err != nil || product.Version == "" {
			slog.Error("Milo version metadata is invalid", "error", err)
			os.Exit(1)
		}
		fmt.Println("Milo " + product.Version)
		return
	}
	if err := app.Run(assets); err != nil {
		slog.Error("Milo exited with an error", "error", err)
		os.Exit(1)
	}
}
