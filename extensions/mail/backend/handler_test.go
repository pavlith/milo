package backend

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestMailHandlerReadsPrivateStore(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		"INSERT INTO accounts VALUES ('fixture', 'fixture@example.invalid')",
		"INSERT INTO folders VALUES ('inbox', 'fixture', 'INBOX', 1)",
		"INSERT INTO messages(folder_id,uid,subject,sender,received_at,unread,text_body) VALUES ('inbox',1,'Hello','sender@example.invalid',1,1,'test body')",
	} {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			_ = s.Close()
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	h := Handler()
	req := protocol.DataRequest{ID: ID + ".messages", Input: json.RawMessage(`{"folderId":"inbox","limit":10}`)}
	assertCode := func(req protocol.DataRequest, code int) {
		t.Helper()
		_, err := h.QueryData(ctx, ID, req)
		var failure *protocol.Error
		if !errors.As(err, &failure) || failure.Code != code {
			t.Fatalf("want code %d, got %v", code, err)
		}
	}
	assertCode(req, protocol.Unavailable)
	if err := h.Activate(ctx, nil, protocol.Init{ID: ID, DataDir: dir}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Deactivate(ctx) })
	data, err := h.QueryData(ctx, ID, req)
	if err != nil {
		t.Fatal(err)
	}
	var page Page
	if err := json.Unmarshal(data, &page); err != nil || len(page.Messages) != 1 || page.Messages[0].Subject != "Hello" {
		t.Fatalf("page: %+v, %v", page, err)
	}
	bodyReq := protocol.DataRequest{ID: ID + ".message", Input: json.RawMessage(`{"folderId":"inbox","id":1}`)}
	data, err = h.QueryData(ctx, ID, bodyReq)
	var message Message
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &message); err != nil || message.TextBody != "test body" {
		t.Fatalf("message: %+v, %v", message, err)
	}
	assertCode(protocol.DataRequest{ID: ID + ".message", Input: json.RawMessage(`{"folderId":"other","id":1}`)}, protocol.Unavailable)
	assertCode(protocol.DataRequest{ID: ID + ".messages", Input: json.RawMessage(`{"folderId":"inbox","limit":1000}`)}, protocol.InvalidArguments)
	if err := h.Deactivate(ctx); err != nil {
		t.Fatal(err)
	}
	assertCode(req, protocol.Unavailable)
}
