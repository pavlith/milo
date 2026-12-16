package main

import (
	"context"
	"fmt"
	"os"

	"github.com/pavlith/milo/plugins/project/backend"
	milo "github.com/pavlith/milo/sdk/go"
)

func main() {
	if err := milo.Serve(context.Background(), backend.Handler()); err != nil {
		fmt.Fprintln(os.Stderr, "project plugin transport failed")
		os.Exit(1)
	}
}
