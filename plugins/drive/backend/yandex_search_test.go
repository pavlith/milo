package backend

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCloudSearchContinuation(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()

	total := 130
	y := &yandexProvider{store: store, token: oauthToken{Account: "search"}, http: &http.Client{Transport: oauthTestTransport(func(req *http.Request) (*http.Response, error) {
		offset, err := pageOffset(req.URL.Query().Get("offset"))
		must(t, err)
		if req.URL.Path != "/v1/disk/resources/files" {
			t.Fatalf("unexpected URL: %s", req.URL)
		}
		page := remotePage{Total: &total}
		for i := offset; i < min(offset+cloudSearchPage, total); i++ {
			name := fmt.Sprintf("other-%d.txt", i)
			if i >= 100 {
				name = fmt.Sprintf("Report %d.txt", i)
			}
			page.Items = append(page.Items, remoteResource{Path: "disk:/folder/"+name, Name: name, Type: "file"})
		}
		data, err := json.Marshal(page)
		must(t, err)
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(data)))}, nil
	})}}
	req := browseRequest{Resource: cloudRoot, Global: true, Search: " REPORT  txt "}
	first, err := y.list(ctx, req)
	must(t, err)
	if len(first.Items) != 0 || first.Next != "100" {
		t.Fatalf("unexpected empty page: %+v", first)
	}
	req.After = first.Next
	second, err := y.list(ctx, req)
	must(t, err)
	if len(second.Items) != pageSize || second.Next != "124" {
		t.Fatalf("unexpected second page: %+v", second)
	}
	req.After = second.Next
	last, err := y.list(ctx, req)
	must(t, err)
	if len(last.Items) != 6 || last.Next != "" {
		t.Fatalf("unexpected last page: %+v", last)
	}
	if second.Items[0].ID == last.Items[0].ID || second.Items[0].Parent != last.Items[0].Parent {
		t.Fatal("invalid search IDs")
	}
}

func TestCloudHeaderRejectsStaleCachedPaths(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()

	y := &yandexProvider{store: store, token: oauthToken{Account: "search"}}
	ids, err := y.pathIDs(ctx, []string{"disk:/report-old.txt", "disk:/report-folder", "disk:/report-denied.txt"})
	must(t, err)
	y.http = &http.Client{Transport: oauthTestTransport(func(req *http.Request) (*http.Response, error) {
		status, body := http.StatusOK, "{}"
		if req.URL.Path == "/v1/disk/resources/files" {
			body = `{"items":[{"path":"disk:/report-new.txt","name":"report-new.txt","type":"file"}]}`
		} else {
			switch req.URL.Query().Get("path") {
			case "disk:/report-old.txt":
				status = http.StatusNotFound
			case "disk:/report-denied.txt":
				status = http.StatusForbidden
			case "disk:/report-folder":
				body = `{"path":"disk:/report-folder","name":"report-folder","type":"dir"}`
			default:
				t.Fatalf("unexpected URL: %s", req.URL)
			}
		}
		return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	results := y.searchHeader(ctx, "report", 10)
	if len(results) != 2 || results[0].Title != "report-new.txt" || results[1].ID != ids["disk:/report-folder"] {
		t.Fatalf("unexpected search results: %+v", results)
	}
	if _, err := y.resolve(ctx, ids["disk:/report-old.txt"]); !errors.Is(err, errNotFound) {
		t.Fatalf("stale ID not removed: %v", err)
	}
	if _, err := y.resolve(ctx, ids["disk:/report-denied.txt"]); err != nil {
		t.Fatalf("temporary access error removed ID: %v", err)
	}
}
