package data

import (
	"context"
	"encoding/json"
	"testing"
)

func TestClientWire(t *testing.T) {
	c := NewClient(func(_ context.Context, method string, params, result any) error {
		if method != WriteMethod {
			t.Fatalf("method: %s", method)
		}
		req := params.(Request)
		if req.Operation != "collection.create" {
			t.Fatalf("operation: %s", req.Operation)
		}
		var input CreateRequest
		if err := json.Unmarshal(req.Input, &input); err != nil || input.Name != "Test" {
			t.Fatalf("input: %+v %v", input, err)
		}
		*result.(*Collection) = Collection{ID: input.ID, Name: input.Name, Revision: 1}
		return nil
	})
	got, err := c.CreateCollection(t.Context(), CreateRequest{ID: "test", Name: "Test"})
	if err != nil || got.Revision != 1 {
		t.Fatalf("result: %+v %v", got, err)
	}
}
