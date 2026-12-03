package milo

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestServeNegotiatesAndDispatches(t *testing.T) {
	host, extension := net.Pipe()
	defer extension.Close()
	defer host.Close()

	owner := "test.extension"
	stopped := make(chan struct{})
	done := make(chan error, 1)
	logs := make(chan protocol.Log, 1)
	go func() {
		done <- ServeStreams(t.Context(), extension, extension, Handler{
			Activate: func(ctx context.Context, client *Client, init protocol.Init) error {
				if init.ID != owner || init.DataDir != "/extension-data" || init.Session != "host-session" {
					return errors.New("wrong initialization passed to the SDK")
				}
				return client.Log(ctx, "info", "activated")
			},
			Actions: map[string]func(context.Context, map[string]string) error{
				owner + ".ping": func(_ context.Context, args map[string]string) error {
					if args["message"] != "ping" {
						return errors.New("missing SDK arguments")
					}
					return nil
				},
			},
			Data: map[string]func(context.Context, json.RawMessage) (any, error){
				owner + ".read": func(_ context.Context, _ json.RawMessage) (any, error) {
					return map[string]int{"count": 2}, nil
				},
			},
			Deactivate: func(context.Context) error {
				close(stopped)
				return nil
			},
		})
	}()
	peer := protocol.NewPeer(t.Context(), host, host, func(_ context.Context, method string, params json.RawMessage) (any, *protocol.Error) {
		var entry protocol.Log
		if method != "logger.write" || protocol.Decode(params, &entry) != nil {
			return nil, &protocol.Error{Code: protocol.InvalidArguments, Message: "unexpected host call"}
		}
		logs <- entry
		return nil, nil
	})
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	init := protocol.Init{APIVersion: "bogus", ID: owner, DataDir: "/extension-data", Session: "host-session"}
	var ready protocol.Ready
	err := peer.Call(ctx, "extension/initialize", init, &ready)
	var failure *protocol.Error
	if !errors.As(err, &failure) || failure.Code != protocol.Incompatible {
		t.Fatalf("invalid version accepted: %v", err)
	}

	init.APIVersion = protocol.Version
	if err := peer.Call(ctx, "extension/initialize", init, &ready); err != nil ||
		ready.APIVersion != protocol.Version || ready.Session != init.Session {
		t.Fatalf("initialization: %+v, %v", ready, err)
	}
	action := protocol.Reference{ID: owner + ".ping", Args: map[string]string{"message": "ping"}}
	if err := peer.Call(ctx, "action/invoke", action, nil); !errors.As(err, &failure) || failure.Code != protocol.Unavailable {
		t.Fatalf("action was callable before activation: %v", err)
	}
	if err := peer.Call(ctx, "extension/activate", nil, nil); err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || <-logs != (protocol.Log{Level: "info", Message: "activated"}) {
		t.Fatal("SDK activation did not log through the peer")
	}
	if err := peer.Call(ctx, "action/invoke", action, nil); err != nil {
		t.Fatal(err)
	}
	var data map[string]int
	request := protocol.DataRequest{ID: owner + ".read", Input: json.RawMessage("{}")}
	if err := peer.Call(ctx, "data/query", request, &data); err != nil || data["count"] != 2 {
		t.Fatalf("data query: %v, %v", data, err)
	}
	request.ID = "other.owner.read"
	if err := peer.Call(ctx, "data/query", request, &data); !errors.As(err, &failure) || failure.Code != protocol.InvalidArguments {
		t.Fatalf("foreign data query: %v", err)
	}
	if err := peer.Call(ctx, "extension/shutdown", nil, nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-stopped:
	default:
		t.Fatal("SDK shutdown hook did not run")
	}
	if err := peer.Call(ctx, "action/invoke", action, nil); !errors.As(err, &failure) || failure.Code != protocol.Unavailable {
		t.Fatalf("action was callable after shutdown: %v", err)
	}
	host.Close()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, io.ErrShortWrite) {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("SDK remained active after transport closed")
	}
}
