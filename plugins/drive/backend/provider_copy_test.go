package backend

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestProviderCopyPreservesSourceAndDestination(t *testing.T) {
	ctx := t.Context()
	a, err := Open(ctx, t.TempDir())
	must(t, err)
	defer a.Close()
	b, err := Open(ctx, t.TempDir())
	must(t, err)
	defer b.Close()
	source, target := localProvider{a}, localProvider{b}
	data := bytes.Repeat([]byte("copy me"), 1000)
	must(t, source.uploadEntry(ctx, "root", "note.txt", bytes.NewReader(data), int64(len(data))))
	page, err := source.list(ctx, browseRequest{Resource: "root"})
	must(t, err)
	item, err := source.entry(ctx, page.Items[0].ID)
	must(t, err)
	ref := Ref{ID: item.ID, Revision: item.Revision}
	var done int64
	must(t, copyProviderFile(ctx, source, target, item, ref, "root", func(n int64) { done = n }))
	if done != int64(len(data)) {
		t.Fatal("incorrect progress")
	}
	page, err = target.list(ctx, browseRequest{Resource: "root"})
	must(t, err)
	if len(page.Items) != 1 {
		t.Fatal("copy missing")
	}
	copied := page.Items[0]
	stream, err := target.downloadEntry(ctx, copied)
	must(t, err)
	got, err := io.ReadAll(stream)
	must(t, err)
	must(t, stream.Close())
	if !bytes.Equal(got, data) {
		t.Fatal("copy content differs")
	}
	if err := copyProviderFile(ctx, source, target, item, ref, "root", func(int64) {}); !errors.Is(err, errConflict) {
		t.Fatalf("destination collision: %v", err)
	}
	after, err := source.entry(ctx, item.ID)
	must(t, err)
	if after.Revision != item.Revision || after.Trashed {
		t.Fatal("copy modified source")
	}
	after, err = target.entry(ctx, copied.ID)
	must(t, err)
	if after.Revision != copied.Revision || after.Version != copied.Version {
		t.Fatal("copy overwrote destination")
	}
}

type shortCopySource struct {
	fileProvider
}

func (s shortCopySource) downloadEntry(context.Context, Entry) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("x")), nil
}

func TestProviderCopyRejectsIncompleteSource(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()
	p := localProvider{store}
	must(t, p.uploadEntry(ctx, "root", "test.txt", strings.NewReader("abc"), 3))
	page, err := p.list(ctx, browseRequest{Resource: "root"})
	must(t, err)
	item, err := p.entry(ctx, page.Items[0].ID)
	must(t, err)
	err = copyProviderFile(ctx, shortCopySource{p}, p, item, Ref{ID: item.ID, Revision: item.Revision}, "root", func(int64) {})
	if !errors.Is(err, failure("fileChanged")) {
		t.Fatalf("expected incomplete source error, got %v", err)
	}
}

func TestProviderCopyRejectsInvalidRequests(t *testing.T) {
	d := &desktopDrive{}
	id := "00000000000000000000000000000001"
	for _, op := range []fileOperation{
		{Operation: "move", Parent: cloudRoot, Entries: []Ref{{ID: id}}},
		{Operation: "copy", Parent: "root", Entries: []Ref{{ID: id}}},
		{Operation: "copy", Parent: cloudTrash, Entries: []Ref{{ID: id}}},
		{Operation: "copy", Parent: cloudRoot, Entries: []Ref{{ID: id}, {ID: id}}},
	} {
		if err := d.beginProviderCopy(op); err == nil {
			t.Fatalf("invalid request accepted: %+v", op)
		}
	}
}

func TestVerifiedProviderMoveKeepsRecoverableOriginal(t *testing.T) {
	ctx := t.Context()
	a, err := Open(ctx, t.TempDir())
	must(t, err)
	defer a.Close()
	b, err := Open(ctx, t.TempDir())
	must(t, err)
	defer b.Close()
	source, target := localProvider{a}, localProvider{b}
	must(t, source.uploadEntry(ctx, "root", "note.txt", strings.NewReader("abc"), 3))
	page, err := source.list(ctx, browseRequest{Resource: "root"})
	must(t, err)
	item, err := source.entry(ctx, page.Items[0].ID)
	must(t, err)
	ref := Ref{ID: item.ID, Revision: item.Revision}
	verify := func(ctx context.Context, parent, name string, expected []byte) error {
		p, err := target.list(ctx, browseRequest{Resource: parent})
		if err != nil { return err }
		if len(p.Items) != 1 || p.Items[0].Name != name { return errNotFound }
		stream, err := target.downloadEntry(ctx, p.Items[0])
		if err != nil { return err }
		defer stream.Close()
		got, err := io.ReadAll(stream)
		if err != nil { return err }
		if !bytes.Equal(got, expected) { return failure("fileChanged") }
		return nil
	}
	must(t, moveProviderFile(ctx, source, target, item, ref, "root", func(int64) {}, verify))
	trash, err := source.list(ctx, browseRequest{Resource: "trash"})
	must(t, err)
	if len(trash.Items) != 1 || trash.Items[0].ID != item.ID {
		t.Fatal("original not recoverable in trash")
	}
	must(t, a.Trash(ctx, TrashRequest{Ref: Ref{ID: item.ID, Revision: trash.Items[0].Revision}, Restore: true}))
	restored, err := source.entry(ctx, item.ID)
	must(t, err)
	if restored.Version != item.Version { t.Fatal("original version was lost") }
}

func TestVerifiedProviderMoveDoesNotTrashOnVerificationFailure(t *testing.T) {
	ctx := t.Context()
	a, err := Open(ctx, t.TempDir())
	must(t, err)
	defer a.Close()
	b, err := Open(ctx, t.TempDir())
	must(t, err)
	defer b.Close()
	source, target := localProvider{a}, localProvider{b}
	must(t, source.uploadEntry(ctx, "root", "note.txt", strings.NewReader("abc"), 3))
	page, err := source.list(ctx, browseRequest{Resource: "root"})
	must(t, err)
	item, err := source.entry(ctx, page.Items[0].ID)
	must(t, err)
	err = moveProviderFile(ctx, source, target, item, Ref{ID: item.ID, Revision: item.Revision}, "root",
		func(int64) {}, func(context.Context, string, string, []byte) error { return errNetwork })
	if !errors.Is(err, failure("moveSourceKept")) { t.Fatalf("unexpected error: %v", err) }
	current, err := source.entry(ctx, item.ID)
	must(t, err)
	if current.Trashed || current.Revision != item.Revision { t.Fatal("original changed") }
}

func TestVerifiedProviderMoveRejectsChangedSource(t *testing.T) {
	ctx := t.Context()
	a, err := Open(ctx, t.TempDir())
	must(t, err)
	defer a.Close()
	b, err := Open(ctx, t.TempDir())
	must(t, err)
	defer b.Close()
	source, target := localProvider{a}, localProvider{b}
	must(t, source.uploadEntry(ctx, "root", "note.txt", strings.NewReader("abc"), 3))
	page, err := source.list(ctx, browseRequest{Resource: "root"})
	must(t, err)
	item, err := source.entry(ctx, page.Items[0].ID)
	must(t, err)
	ref := Ref{ID: item.ID, Revision: item.Revision}
	err = moveProviderFile(ctx, source, target, item, ref, "root", func(int64) {},
		func(ctx context.Context, _, _ string, _ []byte) error {
			return a.Move(ctx, Location{Ref: ref, Name: "changed.txt"})
		})
	if !errors.Is(err, failure("moveSourceKept")) { t.Fatalf("unexpected error: %v", err) }
	current, err := source.entry(ctx, item.ID)
	must(t, err)
	if current.Trashed || current.Name != "changed.txt" { t.Fatal("changed original lost") }
}
