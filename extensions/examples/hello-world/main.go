package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const namespace = "example.hello"

func main() {
	if err := serve(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func serve(ctx context.Context) error {
	var client *milo.Client
	return milo.Serve(ctx, milo.Handler{
		Activate: func(ctx context.Context, api *milo.Client, _ protocol.Init) error {
			client = api
			return api.Log(ctx, "info", "Hello World activated")
		},
		Actions: map[string]func(context.Context, map[string]string) error{
			namespace + ".greet": func(ctx context.Context, args map[string]string) error {
				name := strings.TrimSpace(args["name"])
				if len(name) > 80 || (len(args) > 0 && (len(args) != 1 || args["name"] == "")) {
					return &protocol.Error{Code: protocol.InvalidArguments, Message: "provide a name of at most 80 bytes"}
				}
				if name == "" {
					name = "World"
				}
				greeting := fmt.Sprintf("Hello, %s!", name)
				if err := client.Log(ctx, "info", greeting); err != nil {
					return err
				}
				_, err := client.Notify(ctx, protocol.Notification{
					Title: greeting, Description: "Sent by the Hello World backend",
					Actions: []protocol.Reference{{ID: namespace + ".open"}},
				})
				return err
			},
		},
		Search: map[string]func(context.Context, protocol.Query) ([]protocol.Result, error){
			namespace + ".search": func(ctx context.Context, query protocol.Query) ([]protocol.Result, error) {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				if !strings.Contains("hello world greeting example", strings.ToLower(strings.TrimSpace(query.Query))) {
					return nil, nil
				}
				return []protocol.Result{{
					ID: namespace + ".result", Title: "Hello World Extension", Description: "Open the greeting editor",
					Action: &protocol.Reference{ID: namespace + ".open"},
				}}, nil
			},
		},
	})
}
