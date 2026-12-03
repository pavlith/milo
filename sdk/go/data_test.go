package milo

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestQueryDataLimits(t *testing.T) {
	h := Handler{Data: map[string]func(context.Context, json.RawMessage) (any, error){
		"test.owner.large": func(context.Context, json.RawMessage) (any, error) {
			return strings.Repeat("x", protocol.MaxDataReply), nil
		},
	}}
	for _, tc := range []struct {
		id, input string
		code      int
	}{
		{"other.owner.large", "{}", protocol.InvalidArguments},
		{"test.owner.large", "[]", protocol.InvalidArguments},
		{"test.owner.large", "{}", protocol.Internal},
		{"test.owner.missing", "{}", protocol.Unavailable},
		{"test.owner.large", "{"+strings.Repeat(" ", protocol.MaxDataRequest)+"}", protocol.InvalidArguments},
	} {
		_, err := h.QueryData(t.Context(), "test.owner", protocol.DataRequest{ID: tc.id, Input: json.RawMessage(tc.input)})
		var failure *protocol.Error
		if !errors.As(err, &failure) || failure.Code != tc.code {
			t.Fatalf("%s: expected %d, got %v", tc.id, tc.code, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := h.QueryData(ctx, "test.owner", protocol.DataRequest{ID: "test.owner.large", Input: json.RawMessage("{}")}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled query: %v", err)
	}
}
