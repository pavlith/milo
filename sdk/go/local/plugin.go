// Package local connects an plugin's private store to its SDK operations.
package local

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"sync"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Operations are bound after the store opens. The backend still runs all calls
// through the owning activation, in the subprocess or bundled transport.
type Operations[S any] struct {
	// Connect binds activation-scoped SDK clients before publishing the store.
	Connect      func(S, *milo.Client)
	AfterAction  func(S)
	Integrations map[string]func(S, context.Context, json.RawMessage) (protocol.IntegrationResult, error)
	Actions      map[string]func(S, context.Context, map[string]string) error
	Data         map[string]func(S, context.Context, json.RawMessage) (any, error)
	Search       map[string]func(S, context.Context, protocol.Query) ([]protocol.Result, error)
}

func Handler[S interface{ Close() error }](
	owner string, open func(context.Context, string) (S, error), ops Operations[S],
) milo.Handler {
	var mu sync.Mutex
	var store S
	var active, stopped bool
	current := func() (S, error) {
		mu.Lock()
		defer mu.Unlock()
		if !active {
			return store, Unavailable()
		}
		return store, nil
	}
	handler := milo.Handler{
		Activate: func(ctx context.Context, client *milo.Client, init protocol.Init) error {
			if init.ID != owner {
				return &protocol.Error{Code: protocol.PermissionDenied, Message: "wrong plugin owner"}
			}
			mu.Lock()
			defer mu.Unlock()
			if active || stopped || ctx.Err() != nil {
				return Unavailable()
			}
			result, err := open(ctx, init.DataDir)
			if err != nil {
				return err
			}
			if ops.Connect != nil && client != nil {
				ops.Connect(result, client)
			}
			store, active = result, true
			return nil
		},
		Deactivate: func(context.Context) error {
			mu.Lock()
			defer mu.Unlock()
			stopped = true
			if !active {
				return nil
			}
			active = false
			return store.Close()
		},
		Integrations: make(map[string]func(context.Context, json.RawMessage) (protocol.IntegrationResult, error), len(ops.Integrations)),
		Actions:      make(map[string]func(context.Context, map[string]string) error, len(ops.Actions)),
		Data:         make(map[string]func(context.Context, json.RawMessage) (any, error), len(ops.Data)),
		Search:       make(map[string]func(context.Context, protocol.Query) ([]protocol.Result, error), len(ops.Search)),
	}
	for name, run := range ops.Integrations {
		handler.Integrations[owner+"."+name] = func(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
			store, err := current()
			if err != nil {
				return protocol.IntegrationResult{}, err
			}
			return run(store, ctx, input)
		}
	}
	for name, run := range ops.Actions {
		handler.Actions[owner+"."+name] = func(ctx context.Context, args map[string]string) error {
			store, err := current()
			if err != nil {
				return err
			}
			if err := run(store, ctx, args); err != nil {
				return err
			}
			if ops.AfterAction != nil {
				ops.AfterAction(store)
			}
			return nil
		}
	}
	for name, run := range ops.Data {
		handler.Data[owner+"."+name] = func(ctx context.Context, input json.RawMessage) (any, error) {
			store, err := current()
			if err != nil {
				return nil, err
			}
			return run(store, ctx, input)
		}
	}
	for name, run := range ops.Search {
		handler.Search[owner+"."+name] = func(ctx context.Context, request protocol.Query) ([]protocol.Result, error) {
			store, err := current()
			if err != nil {
				return nil, err
			}
			return run(store, ctx, request)
		}
	}
	return handler
}

// ActionJSON decodes typed action input carried in bounded p0, p1, ... arguments.
func ActionJSON[S, T any](run func(S, context.Context, T) error) func(S, context.Context, map[string]string) error {
	return func(store S, ctx context.Context, args map[string]string) error {
		var input T
		if err := DecodeActionJSON(args, "p", &input); err != nil {
			return err
		}
		return run(store, ctx, input)
	}
}

// DecodeActionJSON joins numbered action arguments and decodes one JSON value.
// The prefix names the existing wire format used by the calling plugin.
func DecodeActionJSON(args map[string]string, prefix string, target any) error {
	if len(args) == 0 || len(args) > 16 {
		return Invalid()
	}
	var payload strings.Builder
	for i := range len(args) {
		value, ok := args[prefix+strconv.Itoa(i)]
		if !ok || len(value) > 512 {
			return Invalid()
		}
		payload.WriteString(value)
	}
	if err := protocol.Decode([]byte(payload.String()), target); err != nil {
		return Invalid()
	}
	return nil
}

func DataJSON[S, T, R any](run func(S, context.Context, T) (R, error)) func(S, context.Context, json.RawMessage) (any, error) {
	return func(store S, ctx context.Context, raw json.RawMessage) (any, error) {
		var input T
		if err := protocol.Decode(raw, &input); err != nil {
			return nil, Invalid()
		}
		return run(store, ctx, input)
	}
}

func Invalid() error {
	return &protocol.Error{Code: protocol.InvalidArguments, Message: "invalid plugin request"}
}

func Unavailable() error {
	return &protocol.Error{Code: protocol.Unavailable, Message: "resource unavailable or changed"}
}
