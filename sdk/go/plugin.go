// Package milo is the Go SDK for Milo plugin backends.
package milo

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/protocol"
)

type Handler struct {
	Integrations map[string]func(context.Context, json.RawMessage) (protocol.IntegrationResult, error)
	Activate     func(context.Context, *Client, protocol.Init) error
	Deactivate   func(context.Context) error
	Actions      map[string]func(context.Context, map[string]string) error
	Search       map[string]func(context.Context, protocol.Query) ([]protocol.Result, error)
	Tasks        map[string]func(context.Context) error
	Data         map[string]func(context.Context, json.RawMessage) (any, error)
}

type Client struct {
	request func(context.Context, string, any, any) error
}

// NewClient connects SDK operations to a host transport. Plugin handlers
// receive their session client from the host or Serve.
func NewClient(request func(context.Context, string, any, any) error) *Client {
	return &Client{request: request}
}

func (c *Client) call(ctx context.Context, method string, params, result any) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return c.request(ctx, method, params, result)
}

func (c *Client) Log(ctx context.Context, level, message string) error {
	return c.call(ctx, "logger.write", protocol.Log{Level: level, Message: message}, nil)
}

func (c *Client) Notify(ctx context.Context, message protocol.Notification) (string, error) {
	var id string
	err := c.call(ctx, "notify.publish", message, &id)
	return id, err
}

func (c *Client) Invoke(ctx context.Context, reference protocol.Reference) error {
	return c.call(ctx, "action.invoke", reference, nil)
}

func (c *Client) Theme(ctx context.Context) (string, error) {
	var theme string
	err := c.call(ctx, "settings.theme", nil, &theme)
	return theme, err
}

func (c *Client) RunTask(ctx context.Context, task protocol.Task) (int, error) {
	var run int
	err := c.call(ctx, "task.run", task, &run)
	return run, err
}

func (c *Client) IntegrationAvailable(ctx context.Context, capability protocol.Capability, operation string) (bool, error) {
	var available bool
	err := c.call(ctx, "integration.available", protocol.IntegrationRequest{Capability: capability, Operation: operation}, &available)
	return available, err
}

func (c *Client) CallIntegration(ctx context.Context, capability protocol.Capability, operation string, input, output any) error {
	raw, err := json.Marshal(input)
	if err != nil {
		return err
	}
	var value json.RawMessage
	if err := c.call(ctx, "integration.call", protocol.IntegrationRequest{Capability: capability, Operation: operation, Input: raw}, &value); err != nil {
		return err
	}
	if output == nil {
		return nil
	}
	return protocol.Decode(value, output)
}

// Serve reserves stdin and stdout for JSON-RPC. Use stderr for diagnostics.
func Serve(ctx context.Context, handler Handler) error {
	return ServeStreams(ctx, os.Stdin, os.Stdout, handler)
}

func ServeStreams(ctx context.Context, input io.Reader, output io.Writer, handler Handler) error {
	var mu sync.Mutex
	var init protocol.Init
	var active, started bool
	client := &Client{}
	ready := make(chan struct{})
	peer := protocol.NewPeer(ctx, input, output, func(ctx context.Context, method string, params json.RawMessage) (any, *protocol.Error) {
		<-ready
		mu.Lock()
		if method == "extension/initialize" {
			defer mu.Unlock()
			var wire protocol.Init
			if init.Session != "" || protocol.Decode(params, &wire) != nil || wire.APIVersion != protocol.Version ||
				wire.Session == "" || wire.ID == "" || wire.DataDir == "" {
				return nil, &protocol.Error{Code: protocol.Incompatible, Message: "incompatible initialize request"}
			}
			init = wire
			return protocol.Ready{APIVersion: protocol.Version, Session: wire.Session}, nil
		}
		identity := init
		switch method {
		case "extension/activate":
			allowed := identity.ID != "" && !started
			if allowed {
				started = true
			}
			mu.Unlock()
			if !allowed {
				return nil, unavailable()
			}
			if handler.Activate != nil {
				if err := handler.Activate(ctx, client, identity); err != nil {
					return result(nil, err)
				}
			}
			mu.Lock()
			active = started && init.ID == identity.ID
			mu.Unlock()
			return nil, nil
		case "extension/shutdown":
			wasStarted := started
			active, started = false, false
			// A second activation on this connection is disallowed.
			init = protocol.Init{Session: identity.Session}
			mu.Unlock()
			if wasStarted && handler.Deactivate != nil {
				return result(nil, handler.Deactivate(ctx))
			}
			return nil, nil
		default:
			allowed := active
			mu.Unlock()
			if !allowed {
				return nil, unavailable()
			}
		}
		switch method {
		case "action/invoke":
			var req protocol.Reference
			if protocol.Decode(params, &req) != nil {
				return nil, invalid()
			}
			if run := handler.Actions[req.ID]; run != nil {
				return result(nil, run(ctx, req.Args))
			}
		case "search/query":
			var req protocol.Query
			if protocol.Decode(params, &req) != nil {
				return nil, invalid()
			}
			if query := handler.Search[req.ID]; query != nil {
				return result(query(ctx, req))
			}
		case "integration/invoke":
			var req protocol.DataRequest
			if len(params) > protocol.MaxDataRequest || protocol.Decode(params, &req) != nil {
				return nil, invalid()
			}
			return result(handler.InvokeIntegration(ctx, identity.ID, req))
		case "data/query":
			var req protocol.DataRequest
			if protocol.Decode(params, &req) != nil || len(params) > protocol.MaxDataRequest {
				return nil, invalid()
			}
			value, err := handler.QueryData(ctx, identity.ID, req)
			return result(value, err)
		case "task/run":
			var req protocol.Task
			if protocol.Decode(params, &req) != nil {
				return nil, invalid()
			}
			if run := handler.Tasks[req.ID]; run != nil {
				return result(nil, run(ctx))
			}
		default:
			return nil, &protocol.Error{Code: -32601, Message: "method not found"}
		}
		return nil, unavailable()
	})
	client.request = peer.Call
	close(ready)
	<-peer.Done()
	if err := peer.Err(); !errors.Is(err, io.EOF) && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

// InvokeIntegration dispatches only through the separate integration handler table.
func (h Handler) InvokeIntegration(ctx context.Context, owner string, req protocol.DataRequest) (protocol.IntegrationResult, error) {
	if !req.Valid() || owner == "" || !strings.HasPrefix(req.ID, owner+".") {
		return protocol.IntegrationResult{}, invalid()
	}
	if err := ctx.Err(); err != nil {
		return protocol.IntegrationResult{}, err
	}
	run := h.Integrations[req.ID]
	if run == nil {
		return protocol.IntegrationResult{}, unavailable()
	}
	value, err := run(ctx, req.Input)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return protocol.IntegrationResult{}, err
	}
	encoded, err := json.Marshal(value)
	if err != nil || len(encoded) > protocol.MaxDataReply {
		return protocol.IntegrationResult{}, &protocol.Error{Code: protocol.Internal, Message: "invalid or oversized integration result"}
	}
	return value, nil
}

// QueryData shares validation and response limits across both transports.
func (h Handler) QueryData(ctx context.Context, owner string, req protocol.DataRequest) (json.RawMessage, error) {
	if !req.Valid() || !strings.HasPrefix(req.ID, owner+".") || owner == "" {
		return nil, invalid()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	query := h.Data[req.ID]
	if query == nil {
		return nil, unavailable()
	}
	value, err := query(ctx, req.Input)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(value)
	if err != nil || len(encoded) > protocol.MaxDataReply {
		return nil, &protocol.Error{Code: protocol.Internal, Message: "invalid or oversized data result"}
	}
	return encoded, nil
}

func result(value any, err error) (any, *protocol.Error) {
	switch {
	case err == nil:
		return value, nil
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return nil, &protocol.Error{Code: protocol.Cancelled, Message: "request cancelled"}
	default:
		var failure *protocol.Error
		if errors.As(err, &failure) {
			return nil, failure
		}
		return nil, &protocol.Error{Code: protocol.Internal, Message: "plugin operation failed"}
	}
}

func invalid() *protocol.Error {
	return &protocol.Error{Code: protocol.InvalidArguments, Message: "invalid arguments"}
}
func unavailable() *protocol.Error {
	return &protocol.Error{Code: protocol.Unavailable, Message: "plugin handler unavailable"}
}

// DataStore accesses the activation-owned system data store.
func (c *Client) DataStore() *dataapi.Client { return dataapi.NewClient(c.call) }
