package agent

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	drivebackend "github.com/pavlith/milo/plugins/drive/backend"
	taskbackend "github.com/pavlith/milo/plugins/project/backend"
	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/data"
	knowledge "github.com/pavlith/milo/services/graph"
)

func TestAgentContextWithTaskAndDriveProviders(t *testing.T) {
	ctx := t.Context()
	manager := lifecycle.NewManager(slog.New(slog.DiscardHandler))
	catalog := data.New(t.TempDir())
	svc, err := knowledge.New(catalog)
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.Register(catalog.Definition()); err != nil {
		t.Fatal(err)
	}
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(manager.Register(svc.Definition()))
	check(manager.Start(ctx))
	t.Cleanup(func() {
		if err := manager.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})

	task := protocol.ResourceRef{Owner: taskbackend.ID, Type: "task", ID: strings.Repeat("a", 32)}
	file := protocol.ResourceRef{Owner: drivebackend.ID, Type: "entry", ID: strings.Repeat("b", 32)}
	tasks, drive := taskbackend.Handler(), drivebackend.Handler()
	activate := func(handler milo.Handler, owner string) {
		t.Helper()
		check(handler.Activate(ctx, nil, protocol.Init{ID: owner, DataDir: t.TempDir()}))
		t.Cleanup(func() {
			if err := handler.Deactivate(context.Background()); err != nil {
				t.Error(err)
			}
		})
	}
	activate(tasks, task.Owner)
	activate(drive, file.Owner)
	action := func(handler milo.Handler, name string, input any) {
		t.Helper()
		payload, err := json.Marshal(input)
		check(err)
		check(handler.Actions[name](ctx, map[string]string{"p0": string(payload)}))
	}

	const notes = "Review the artifact signature"
	const fileText = "Approved release checklist body"
	const filename = "Release checklist.txt"
	upload := strings.Repeat("c", 32)
	action(drive, file.Owner+".upload-begin", drivebackend.Upload{ID: upload, Entry: file.ID, Name: filename, Size: len(fileText), MIME: "text/plain"})
	action(drive, file.Owner+".upload-write", drivebackend.UploadBlock{ID: upload, Data: base64.StdEncoding.EncodeToString([]byte(fileText))})
	action(drive, file.Owner+".upload-finish", drivebackend.EntryID{ID: upload})
	action(tasks, task.Owner+".save", taskbackend.Task{Ref: taskbackend.Ref{ID: task.ID}, Title: "Release task", Notes: notes, Status: "doing", Priority: "high"})
	action(tasks, task.Owner+".relation-add", taskbackend.RelationChange{TaskID: task.ID, Relation: taskbackend.Relation{
		ID: strings.Repeat("d", 32), Kind: "references", Target: file.URI(), Title: filename,
	}})

	attach := func(handler milo.Handler, id string) {
		t.Helper()
		call := func(ctx context.Context, operation string, input, output any) error {
			payload, err := json.Marshal(input)
			if err != nil {
				return err
			}
			response, err := handler.Integrations[id+".knowledge-"+operation](ctx, payload)
			if err != nil {
				return err
			}
			return protocol.Decode(response.Value, output)
		}
		resolve := func(ctx context.Context, ref protocol.ResourceRef) (knowledge.Resource, error) {
			var lookup protocol.ResourceLookup
			if err := call(ctx, "resolve", ref, &lookup); err != nil {
				return knowledge.Resource{}, err
			}
			if !lookup.ValidFor(ref) || lookup.Resource == nil {
				return knowledge.Resource{}, knowledge.ErrNotFound
			}
			return knowledge.Resource{Ref: ref, Title: lookup.Resource.Title, Revision: lookup.Resource.Revision}, nil
		}
		var relations knowledge.RelationResolver
		if handler.Integrations[id+".knowledge-relations"] != nil {
			relations = func(ctx context.Context, ref protocol.ResourceRef) (protocol.ResourceRelations, error) {
				var result protocol.ResourceRelations
				err := call(ctx, "relations", ref, &result)
				return result, err
			}
		}
		scope := &lifecycle.Scope{}
		owner, err := svc.AttachProvider(scope, id, resolve, relations)
		check(err)
		t.Cleanup(func() {
			if err := scope.Close(context.Background()); err != nil {
				t.Error(err)
			}
		})
		check(owner.AttachContent(func(ctx context.Context, request protocol.ResourceContentRequest) (protocol.ResourceContent, error) {
			var content protocol.ResourceContent
			err := call(ctx, "resource-content", request, &content)
			return content, err
		}))
	}
	attach(tasks, task.Owner)
	attach(drive, file.Owner)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Messages []message `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || len(payload.Messages) == 0 {
			t.Errorf("invalid model request: %v", err)
			http.Error(w, "invalid model request", http.StatusBadRequest)
			return
		}
		var tool struct {
			Status  string                   `json:"status"`
			Context knowledge.ContentContext `json:"context"`
		}
		last := payload.Messages[len(payload.Messages)-1].Content
		if err := json.Unmarshal([]byte(last), &tool); err != nil || tool.Status != "content_read" ||
			len(tool.Context.Graph.Edges) != 1 || len(tool.Context.Contents) != 2 || !strings.Contains(last, fileText) {
			t.Errorf("unexpected cross-plugin model payload: %s (%v)", last, err)
		} else {
			taskContent, fileContent := tool.Context.Contents[0], tool.Context.Contents[1]
			if taskContent.Ref != task || taskContent.FragmentID != "task" || taskContent.Revision != "1" || !strings.Contains(taskContent.Text, notes) {
				t.Errorf("unexpected task fragment: %+v", taskContent)
			}
			if fileContent.Ref != file || fileContent.FragmentID != "file-text" || fileContent.Revision != "1" || fileContent.Partial ||
				!strings.Contains(fileContent.Text, filename) || !strings.Contains(fileContent.Text, fileText) {
				t.Errorf("unexpected Drive fragment: %+v", fileContent)
			}
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"Checklist with sources"}}]}`))
	}))
	defer server.Close()
	request := contentCompletion(t)
	request.ResourceContext.Scope[0].Address, request.ResourceContext.Scope[1].Address = task.URI(), file.URI()
	for _, binding := range []struct{ handle, owner string }{{"r1", task.Owner}, {"r2", file.Owner}} {
		request.Messages[2].Content = strings.Replace(request.Messages[2].Content,
			`"handle":"`+binding.handle+`","owner":"example.notes"`, `"handle":"`+binding.handle+`","owner":"`+binding.owner+`"`, 1)
	}
	payload, err := json.Marshal(request)
	check(err)
	workbench := &Workbench{endpoint: server.URL, model: "local-test", client: server.Client(), knowledge: svc}
	reply, err := workbench.Complete(ctx, string(payload))
	check(err)
	if !strings.Contains(reply, notes) || !strings.Contains(reply, filename) || !strings.Contains(reply, fileText) {
		t.Fatalf("unexpected local receipt: %s", reply)
	}
}
