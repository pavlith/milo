package main

import (
	"context"
	"fmt"
	"os"

	"github.com/pavlith/milo/plugins/document/backend"
	milo "github.com/pavlith/milo/sdk/go"
)

func main() {
	if err := milo.Serve(context.Background(), backend.Handler()); err != nil {
		fmt.Fprintln(os.Stderr, "document plugin transport failed")
		os.Exit(1)
	}
}
