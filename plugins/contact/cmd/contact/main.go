package main

import (
	"context"
	"fmt"
	"os"

	"github.com/pavlith/milo/plugins/contact/backend"
	milo "github.com/pavlith/milo/sdk/go"
)

func main() {
	if err := milo.Serve(context.Background(), backend.DesktopHandler()); err != nil {
		fmt.Fprintln(os.Stderr, "Contacts plugin transport failed")
		os.Exit(1)
	}
}
