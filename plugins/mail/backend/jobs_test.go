package backend

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestAccountJobsAndCancellation(t *testing.T) {
	ctx := t.Context()
	keyring := &jobCredentials{failSet: true, values: make(map[string]string)}
	h := HandlerWithCredentials(keyring)
	if err := h.Activate(ctx, nil, protocol.Init{ID: ID, DataDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	defer h.Deactivate(ctx)
	invoke := func(name string, args map[string]string) error {
		return h.Actions[ID+".imap-"+name](ctx, args)
	}
	query := func(name string, out any) {
		t.Helper()
		payload, err := h.QueryData(ctx, ID, protocol.DataRequest{ID: ID + ".imap-" + name, Input: json.RawMessage(`{}`)})
		if err != nil || strings.Contains(string(payload), "synthetic-job-password") {
			t.Fatalf("account response unavailable or exposes the password: %v", err)
		}
		if err := json.Unmarshal(payload, out); err != nil {
			t.Fatal(err)
		}
	}
	wait := func(id, state string) accountJob {
		t.Helper()
		for i := 0; i < 250; i++ {
			var status accountJob
			query("status", &status)
			if status.ID == id && status.State != "running" {
				if status.State != state {
					t.Fatalf("unexpected operation status: %+v", status)
				}
				return status
			}
			time.Sleep(4 * time.Millisecond)
		}
		t.Fatal("account operation did not settle")
		return accountJob{}
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	args := map[string]string{"job": "save-failed", "address": "test@example.invalid", "host": "127.0.0.1",
		"port": strconv.Itoa(listener.Addr().(*net.TCPAddr).Port), "username": "test", "password": "synthetic-job-password"}
	if err := invoke("add", args); err != nil {
		t.Fatal(err)
	}
	if status := wait("save-failed", "failed"); status.Error != ErrCredentialUnavailable.Error() {
		t.Fatalf("unexpected credential error: %s", status.Error)
	}
	var page struct{ Accounts []imapAccountEntry }
	query("accounts", &page)
	if len(page.Accounts) != 0 {
		t.Fatal("account persisted without credentials")
	}
	keyring.failSet = false
	args["job"] = "save"
	if err := invoke("add", args); err != nil {
		t.Fatal(err)
	}
	wait("save", "done")
	args["job"] = "duplicate"
	if err := invoke("add", args); err != nil {
		t.Fatal(err)
	}
	wait("duplicate", "failed")
	query("accounts", &page)
	if len(page.Accounts) != 1 || len(keyring.values) != 1 {
		t.Fatal("duplicate account left settings or an extra keyring item")
	}
	account := page.Accounts[0].ID
	if err := invoke("sync", map[string]string{"job": "sync", "account": account}); err != nil {
		t.Fatal(err)
	}
	if err := invoke("cancel", map[string]string{"job": "stale"}); err != nil {
		t.Fatal(err)
	}
	if err := invoke("sync", map[string]string{"job": "conflict", "account": account}); err == nil {
		t.Fatal("second job started while the original sync was active")
	}
	if err := invoke("cancel", map[string]string{"job": "sync"}); err != nil {
		t.Fatal(err)
	}
	wait("sync", "cancelled")
}

type jobCredentials struct {
	failSet bool
	values  map[string]string
}

func (s *jobCredentials) Get(_ context.Context, id string) ([]byte, error) {
	return []byte(s.values[id]), nil
}

func (s *jobCredentials) Set(_ context.Context, id string, value []byte) error {
	if s.failSet {
		return errors.New("synthetic-job-password must not reach the status response")
	}
	s.values[id] = string(value)
	return nil
}

func (s *jobCredentials) Delete(_ context.Context, id string) error {
	delete(s.values, id)
	return nil
}

func TestMessageFlagJobs(t *testing.T) {
	ctx := t.Context()
	h := Handler()
	if err := h.Activate(ctx, nil, protocol.Init{ID: ID, DataDir: t.TempDir()}); err != nil { t.Fatal(err) }
	defer h.Deactivate(ctx)
	if err := h.Actions[ID+".demo"](ctx, nil); err != nil { t.Fatal(err) }
	var page Page
	query := func(name, input string, out any) {
		t.Helper()
		payload, err := h.QueryData(ctx, ID, protocol.DataRequest{ID: ID+"."+name, Input: json.RawMessage(input)})
		if err != nil { t.Fatal(err) }
		if err := json.Unmarshal(payload, out); err != nil { t.Fatal(err) }
	}
	query("messages", `{"folderId":"milo-demo-inbox","limit":20}`, &page)
	if len(page.Messages) != 2 { t.Fatal("missing fixture") }
	var before accountJob
	query("imap-status", "{}", &before)
	args := map[string]string{"folderId":"milo-demo-inbox","ids":"["+strconv.FormatInt(page.Messages[0].ID,10)+"]","job":"favorite","favorite":"true"}
	if err := h.Actions[ID+".favorite-set"](ctx,args); err != nil { t.Fatal(err) }
	for i:=0;i<250;i++ {
		var status accountJob
		query("imap-status","{}",&status)
		if status.ID=="favorite" && status.State!="running" {
			if status.State!="done" || status.Revision<=before.Revision { t.Fatalf("status: %+v",status) }
			var result Page
			query("messages",`{"folderId":"milo-demo-inbox","limit":20,"favoriteOnly":true}`,&result)
			if len(result.Messages)!=1 || !result.Messages[0].Flagged { t.Fatalf("favorite: %+v",result) }
			args["ids"]="[1,1]"
			if err:=h.Actions[ID+".favorite-set"](ctx,args); err==nil { t.Fatal("duplicate IDs accepted") }
			return
		}
		time.Sleep(4*time.Millisecond)
	}
	t.Fatal("flag job did not finish")
}
