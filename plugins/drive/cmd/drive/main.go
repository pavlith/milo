package main

import (
	"context"
	"fmt"
	"os"

	"github.com/pavlith/milo/plugins/drive/backend"
	milo "github.com/pavlith/milo/sdk/go"
)

func main() {
	if err := milo.Serve(context.Background(), backend.DesktopHandler()); err != nil {
		fmt.Fprintln(os.Stderr, "drive plugin transport failed")
		os.Exit(1)
	}
}
