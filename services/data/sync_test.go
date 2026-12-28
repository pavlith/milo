package data

import (
	"bytes"
	"crypto/rand"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestRecordSyncIndependentProfiles(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	a, _ := startService(t, filepath.Join(root, "a"))
	b, manager := startService(t, filepath.Join(root, "b"))
	cid, x, y, r := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32), strings.Repeat("d", 32)
	pa := SyncPair{Pair: uuid.New(), Device: uuid.New(), Peer: uuid.New(), Collection: cid}
	rand.Read(pa.Key[:])
	pb := pa
	pb.Device, pb.Peer = pa.Peer, pa.Device
	for _, s := range []*Service{a, b} {
		if _, err := s.CreateCollection(ctx, UserOwner, cid, "Shared"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.ReplaceSchema(ctx, UserOwner, cid, 1, "", []Field{{ID: x, Name: "X", Kind: FieldText}, {ID: y, Name: "Y", Kind: FieldText}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.PairRecords(ctx, pa); err != nil {
		t.Fatal(err)
	}
	if err := b.PairRecords(ctx, pb); err != nil {
		t.Fatal(err)
	}
	send := func(from, to *Service, p, q SyncPair) {
		t.Helper()
		wire, err := from.ExportRecords(ctx, p)
		if err != nil {
			t.Fatal(err)
		}
		if err := to.ImportRecords(ctx, q, wire); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := a.CreateRecord(ctx, UserOwner, cid, 2, r, RecordValues{x: []byte(`"initial"`)}); err != nil {
		t.Fatal(err)
	}
	wire, err := a.ExportRecords(ctx, pa)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.ImportRecords(ctx, pb, wire[:len(wire)-1]); !errors.Is(err, ErrPermission) {
		t.Fatal(err)
	}
	if err := manager.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	b, _ = startService(t, filepath.Join(root, "b"))
	// Losing the first response after the peer has committed must not replay
	// the mutation. Keep the two SQLite profiles and transport independent.
	handler := b.RecordSyncHandler(pb)
	endpoint := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/lost" {
			handler.ServeHTTP(httptest.NewRecorder(), r)
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(endpoint.Close)
	if err := a.ExchangeRecords(ctx, pa, endpoint.URL+"/lost", endpoint.Client()); err == nil {
		t.Fatal("expected a lost response")
	}
	if err := a.ExchangeRecords(ctx, pa, endpoint.URL, endpoint.Client()); err != nil {
		t.Fatal(err)
	}
	var queued int
	if err := a.db.QueryRowContext(ctx, "SELECT count(*) FROM data_sync_journal").Scan(&queued); err != nil || queued != 0 {
		t.Fatal(queued, err)
	}
	for range 2 {
		if err := b.ImportRecords(ctx, pb, wire); err != nil {
			t.Fatal(err)
		}
	}
	send(b, a, pb, pa)
	update := func(s *Service, key, value string, rev int64) {
		t.Helper()
		if _, err := s.UpdateRecord(ctx, UserOwner, cid, 2, r, rev, RecordValues{key: []byte(value)}); err != nil {
			t.Fatal(err)
		}
	}
	update(a, x, `"one"`, 1)
	update(b, y, `"two"`, 1)
	send(a, b, pa, pb)
	send(b, a, pb, pa)
	send(a, b, pa, pb)
	for _, s := range []*Service{a, b} {
		row, err := s.GetRecord(ctx, UserOwner, cid, r)
		if err != nil || row.Revision != 3 || string(row.Values[x]) != `"one"` || string(row.Values[y]) != `"two"` {
			t.Fatal(row, err)
		}
	}
	if err := a.DeleteRecord(ctx, UserOwner, cid, 2, r, 3); err != nil {
		t.Fatal(err)
	}
	send(a, b, pa, pb)
	if _, err := b.GetRecord(ctx, UserOwner, cid, r); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	send(b, a, pb, pa)
	r = strings.Repeat("e", 32)
	if _, err := a.CreateRecord(ctx, UserOwner, cid, 2, r, nil); err != nil {
		t.Fatal(err)
	}
	send(a, b, pa, pb)
	send(b, a, pb, pa)
	update(b, x, `"local"`, 1)
	update(a, x, `"conflict-only-value"`, 1)
	wire, err = a.ExportRecords(ctx, pa)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.ImportRecords(ctx, pb, wire); !errors.Is(err, ErrSyncConflict) {
		t.Fatal(err)
	}
	row, err := b.GetRecord(ctx, UserOwner, cid, r)
	if err != nil || string(row.Values[x]) != `"local"` {
		t.Fatal(row, err)
	}
	seq, changes, err := b.PendingConflict(ctx, pb)
	if err != nil || len(changes) != 1 || string(changes[0].Values[x]) != `"conflict-only-value"` {
		t.Fatal(seq, changes, err)
	}
	if err := b.KeepLocal(ctx, pb, seq); err != nil {
		t.Fatal(err)
	}
	if err := b.ImportRecords(ctx, pb, wire); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(root, "snapshot.zip")
	if _, err := b.Backup(ctx, archive); err != nil {
		t.Fatal(err)
	}
	snapshot, err := os.ReadFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range [][]byte{pb.Key[:], pb.fingerprint(), []byte(pb.Device.String()), []byte("conflict-only-value")} {
		if bytes.Contains(snapshot, secret) {
			t.Fatal("snapshot retained device or journal state")
		}
	}
	if _, err := RestoreSnapshot(ctx, archive, filepath.Join(root, "restored")); err != nil {
		t.Fatal(err)
	}
	c, _ := startService(t, filepath.Join(root, "restored"))
	if _, err := c.ExportRecords(ctx, pb); !errors.Is(err, ErrPermission) {
		t.Fatal(err)
	}
	if err := b.RevokeRecords(ctx); err != nil {
		t.Fatal(err)
	}
	if err := b.ImportRecords(ctx, pb, wire); !errors.Is(err, ErrPermission) {
		t.Fatal(err)
	}
}
