package main

import (
	"context"
	"fmt"
	"os"

	"github.com/pavlith/milo/extensions/examples/hello-world/backend"
	milo "github.com/pavlith/milo/sdk/go"
)

func main() {
	if err := milo.Serve(context.Background(), backend.Handler()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
