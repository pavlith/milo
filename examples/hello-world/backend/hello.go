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
				_, err := client.RunTask(ctx, protocol.Task{ID: ID + ".wait", Title: "Hello World demo task", TitleMessage: &protocol.MessageRef{Key: "task.title"}})
				return err
			},

			ID + ".greet": func(ctx context.Context, args map[string]string) error {
				name := strings.TrimSpace(args["name"])
				if len(name) > 80 || (len(args) > 0 && (len(args) != 1 || args["name"] == "")) {
					return &protocol.Error{Code: protocol.InvalidArguments, Message: "provide a name of at most 80 bytes"}
				}
				message := &protocol.MessageRef{Key: "notification.defaultGreeting"}
				greeting := "Hello, World!"
				if name != "" {
					greeting = fmt.Sprintf("Hello, %s!", name)
					message = &protocol.MessageRef{Key: "notification.greeting", Args: []string{name}}
				}
				if err := client.Log(ctx, "info", greeting); err != nil {
					return err
				}
				_, err := client.Notify(ctx, protocol.Notification{
					Title: greeting, TitleMessage: message,
					Description:        "Sent by the Hello World backend",
					DescriptionMessage: &protocol.MessageRef{Key: "notification.description"},
					Actions:            []protocol.Reference{{ID: ID + ".open"}},
				})
				return err
			},
		},
		Search: map[string]func(context.Context, protocol.Query) ([]protocol.Result, error){
			ID + ".search": func(ctx context.Context, query protocol.Query) ([]protocol.Result, error) {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				if !strings.Contains("hello world greeting example привет мир приветствие расширение", strings.ToLower(strings.TrimSpace(query.Query))) {
					return nil, nil
				}
				return []protocol.Result{{
					ID: ID + ".result", Title: "Hello World Extension", Description: "Open the greeting resource",
					TitleMessage:       &protocol.MessageRef{Key: "search.title"},
					DescriptionMessage: &protocol.MessageRef{Key: "search.description"},
					Action:             &protocol.Reference{ID: ID + ".open"},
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
