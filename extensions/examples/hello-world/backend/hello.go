package backend

import (
	"context"
	"fmt"
	"strings"
	"time"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const ID = "example.hello"

func Handler() milo.Handler {
	var client *milo.Client
	return milo.Handler{
		Activate: func(_ context.Context, api *milo.Client, _ protocol.Init) error {
			client = api
			return nil
		},
		Actions: map[string]func(context.Context, map[string]string) error{
			ID + ".start-task": func(ctx context.Context, _ map[string]string) error {
				_, err := client.RunTask(ctx, protocol.Task{ID: ID + ".wait", Title: "Hello World demo task"})
				return err
			},

			ID + ".greet": func(ctx context.Context, args map[string]string) error {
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
					Actions: []protocol.Reference{{ID: ID + ".open"}},
				})
				return err
			},
		},
		Search: map[string]func(context.Context, protocol.Query) ([]protocol.Result, error){
			ID + ".search": func(ctx context.Context, query protocol.Query) ([]protocol.Result, error) {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				if !strings.Contains("hello world greeting example", strings.ToLower(strings.TrimSpace(query.Query))) {
					return nil, nil
				}
				return []protocol.Result{{
					ID: ID + ".result", Title: "Hello World Extension", Description: "Open the greeting resource",
					Action: &protocol.Reference{ID: ID + ".open"},
				}}, nil
			},
		},
		Tasks: map[string]func(context.Context) error{
			ID + ".wait": func(ctx context.Context) error {
				timer := time.NewTimer(4 * time.Second)
				defer timer.Stop()
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-timer.C:
					return nil
				}
			},
		},
	}
}
