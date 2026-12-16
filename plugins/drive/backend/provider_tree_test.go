package backend

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestProviderTreeCopiesPagedFolders(t *testing.T) {
	ctx := t.Context()
	a, err := Open(ctx, t.TempDir())
	must(t, err)
	defer a.Close()
	b, err := Open(ctx, t.TempDir())
	must(t, err)
	defer b.Close()
	source, target := localProvider{a}, localProvider{b}
	root, err := source.apply(ctx, fileOperation{Operation: "mkdir", Parent: "root", Name: "Project"}, Ref{})
	must(t, err)
	child, err := source.apply(ctx, fileOperation{Operation: "mkdir", Parent: root.ID, Name: "Nested"}, Ref{})
	must(t, err)
	for i := 0; i < pageSize+2; i++ {
		must(t, source.uploadEntry(ctx, child.ID, fmt.Sprintf("file-%02d.txt", i), strings.NewReader("abc"), 3))
	}
	_, err = source.apply(ctx, fileOperation{Operation: "mkdir", Parent: root.ID, Name: "Empty"}, Ref{})
	must(t, err)
	rootValue, err := source.entry(ctx, root.ID)
	must(t, err)
	plan, total, err := planProviderTree(ctx, source, rootValue)
	must(t, err)
	if total != int64(3*(pageSize+2)) || len(plan.children) != 2 {
		t.Fatal("incomplete tree plan")
	}
	var done int64
	must(t, copyProviderTree(ctx, source, target, plan, "root", func(n int64) { done = n }))
	if done != total {
		t.Fatal("incorrect progress")
	}
	page, err := target.list(ctx, browseRequest{Resource: "root"})
	must(t, err)
	if len(page.Items) != 1 || page.Items[0].Name != "Project" {
		t.Fatal("root missing")
	}
	page, err = target.list(ctx, browseRequest{Resource: page.Items[0].ID})
	must(t, err)
	if len(page.Items) != 2 {
		t.Fatal("nested or empty folder missing")
	}
	for _, entry := range page.Items {
		files, err := target.list(ctx, browseRequest{Resource: entry.ID})
		must(t, err)
		if entry.Name == "Nested" && (len(files.Items) != pageSize || files.Next == "") {
			t.Fatal("nested pagination missing")
		}
		if entry.Name == "Empty" && len(files.Items) != 0 {
			t.Fatal("empty folder was not empty")
		}
	}
	if err := copyProviderTree(ctx, source, target, plan, "root", func(int64) {}); !errors.Is(err, errConflict) {
		t.Fatalf("expected destination conflict, got %v", err)
	}
}

type failingTreeTarget struct { fileProvider }
func (f failingTreeTarget) uploadEntry(context.Context, string, string, io.Reader, int64) error {
	return errNetwork
}

func TestProviderTreeReportsPartialCopy(t *testing.T) {
	ctx := t.Context()
	a, err := Open(ctx, t.TempDir())
	must(t, err)
	defer a.Close()
	b, err := Open(ctx, t.TempDir())
	must(t, err)
	defer b.Close()
	source, target := localProvider{a}, localProvider{b}
	root, err := source.apply(ctx, fileOperation{Operation: "mkdir", Parent: "root", Name: "Project"}, Ref{})
	must(t, err)
	must(t, source.uploadEntry(ctx, root.ID, "note.txt", strings.NewReader("abc"), 3))
	current, err := source.entry(ctx, root.ID)
	must(t, err)
	plan, _, err := planProviderTree(ctx, source, current)
	must(t, err)
	err = copyProviderTree(ctx, source, failingTreeTarget{target}, plan, "root", func(int64) {})
	if !errors.Is(err, failure("copyPartial")) {
		t.Fatalf("expected partial copy error: %v", err)
	}
	page, err := source.list(ctx, browseRequest{Resource: root.ID})
	must(t, err)
	if len(page.Items) != 1 {
		t.Fatal("source changed")
	}
}
