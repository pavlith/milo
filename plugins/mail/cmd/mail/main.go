package main

import (
	"context"
	"fmt"
	"os"

	"github.com/pavlith/milo/plugins/mail/backend"
	milo "github.com/pavlith/milo/sdk/go"
)

func main() {
	if err := milo.Serve(context.Background(), backend.HandlerWithCredentials(platformCredentials())); err != nil {
		fmt.Fprintln(os.Stderr, "mail plugin transport failed")
		os.Exit(1)
	}
}
