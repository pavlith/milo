package protocol

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func TestProtocolCancellationAndMalformedFrame(t *testing.T) {
	clientStream, serverStream := net.Pipe()
	t.Cleanup(func() { _ = clientStream.Close(); _ = serverStream.Close() })
	entered := make(chan struct{})
	cancelled := make(chan struct{})
	server := NewPeer(t.Context(), serverStream, serverStream, func(ctx context.Context, method string, data json.RawMessage) (any, *Error) {
		if method == "block" {
			close(entered)
			<-ctx.Done()
			close(cancelled)
		}
		return "ok", nil
	})
	client := NewPeer(t.Context(), clientStream, clientStream, nil)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	finished := make(chan error, 1)
	go func() { finished <- client.Call(ctx, "block", nil, nil) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("RPC handler did not start")
	}
	cancel()
	if err := <-finished; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("handler did not receive cancellation")
	}
	var reply string
	if err := client.Call(t.Context(), "ping", nil, &reply); err != nil || reply != "ok" {
		t.Fatalf("peer did not survive cancellation: %q, %v", reply, err)
	}
	if _, err := io.WriteString(clientStream, "{\"jsonrpc\":\"1.0\",\"id\":8}\n"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-server.Done():
		if server.Err() == nil {
			t.Fatal("missing framing diagnostic")
		}
	case <-time.After(time.Second):
		t.Fatal("peer accepted a malformed frame")
	}
}
