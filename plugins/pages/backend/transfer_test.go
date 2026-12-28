package backend

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func beginRequest(id, transfer string, revision int, body []byte) BeginWrite {
	sum := sha256.Sum256(body)
	return BeginWrite{Transfer: transfer, Ref: Ref{ID: id, Revision: revision}, Title: "Document", Size: len(body), SHA256: hex.EncodeToString(sum[:])}
}

func writeAll(t *testing.T, s *Store, req BeginWrite, body []byte) {
	t.Helper()
	ctx := t.Context()
	must(t, s.Begin(ctx, req))
	for offset := 0; offset < len(body); offset += WriteChunkBytes {
		part := WriteChunk{Transfer: req.Transfer, Offset: offset, Data: base64.StdEncoding.EncodeToString(body[offset:min(offset+WriteChunkBytes, len(body))])}
		must(t, s.Write(ctx, part))
		must(t, s.Write(ctx, part))
	}
}

func TestChunkedDocumentRoundTrip(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	id, transfer := strings.Repeat("a", 32), strings.Repeat("b", 32)
	body := []byte(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"cccccccccccccccccccccccccccccccc"},"content":[{"type":"text","text":"` + strings.Repeat("🚀文", 20000) + `"}]}]}}`)
	req := beginRequest(id, transfer, 0, body)
	writeAll(t, s, req, body)
	h, err := s.ReadHeader(ctx, id)
	must(t, err)
	if h != nil {
		t.Fatal("partial document visible")
	}
	must(t, s.Commit(ctx, TransferID{Transfer: transfer}))
	h, err = s.ReadHeader(ctx, id)
	must(t, err)
	if h == nil || h.Size != len(body) || h.Revision != 1 {
		t.Fatalf("header: %+v", h)
	}
	var got []byte
	for len(got) < h.Size {
		reply, err := s.Read(ctx, ReadRequest{Ref: h.Ref, Offset: len(got)})
		must(t, err)
		raw, err := json.Marshal(reply)
		must(t, err)
		if len(raw) > protocol.MaxDataReply {
			t.Fatal("reply exceeds IPC bound")
		}
		part, err := base64.StdEncoding.DecodeString(reply.Data)
		must(t, err)
		if len(part) == 0 {
			t.Fatal("empty chunk")
		}
		got = append(got, part...)
	}
	if string(got) != string(body) {
		t.Fatal("UTF-8 roundtrip failed")
	}
	must(t, s.Save(ctx, SaveRequest{Ref: h.Ref, Title: "Changed", Content: json.RawMessage(empty)}))
	if _, err := s.Read(ctx, ReadRequest{Ref: h.Ref}); err == nil {
		t.Fatal("mixed-revision read accepted")
	}
}

func TestTransferLimitsAndAtomicConflict(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	id, transfer := strings.Repeat("a", 32), strings.Repeat("b", 32)
	body := []byte(empty)
	req := beginRequest(id, transfer, 0, body)
	must(t, s.Begin(ctx, req))
	if err := s.Commit(ctx, TransferID{Transfer: transfer}); err == nil {
		t.Fatal("incomplete commit")
	}
	if err := s.Write(ctx, WriteChunk{Transfer: transfer, Offset: 1, Data: "YQ=="}); err == nil {
		t.Fatal("out-of-order write")
	}
	writeAll(t, s, req, body)
	must(t, s.Save(ctx, SaveRequest{Ref: req.Ref, Title: "Other writer", Content: json.RawMessage(empty)}))
	if err := s.Commit(ctx, TransferID{Transfer: transfer}); err == nil {
		t.Fatal("stale commit")
	}
	got, err := s.Get(ctx, id)
	must(t, err)
	if got.Title != "Other writer" || got.Revision != 1 {
		t.Fatal("conflict overwrote document")
	}
	for i := 1; i <= maxDrafts; i++ {
		must(t, s.Begin(ctx, beginRequest(id, fmt.Sprintf("%032x", i), 1, body)))
	}
	if err := s.Begin(ctx, beginRequest(id, transfer, 1, body)); err == nil {
		t.Fatal("draft limit")
	}
	must(t, s.Cancel(ctx, TransferID{Transfer: fmt.Sprintf("%032x", 1)}))
	must(t, s.Begin(ctx, beginRequest(id, transfer, 1, body)))
	s.drafts[transfer].touch = time.Now().Add(-draftLifetime)
	if err := s.Write(ctx, WriteChunk{Transfer: transfer, Data: "YQ=="}); err == nil {
		t.Fatal("expired transfer")
	}
}

func TestTransferChecksumAndLifecycle(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := openTest(t,ctx,dir)
	must(t, err)
	id, transfer := strings.Repeat("a", 32), strings.Repeat("b", 32)
	body := []byte(empty)
	req := beginRequest(id, transfer, 0, body)
	req.SHA256 = strings.Repeat("0", 64)
	writeAll(t, s, req, body)
	if err := s.Commit(ctx, TransferID{Transfer: transfer}); err == nil {
		t.Fatal("incorrect checksum")
	}
	req = beginRequest(id, transfer, 0, body)
	writeAll(t, s, req, body)
	must(t, s.Close())
	if err := s.Commit(ctx, TransferID{Transfer: transfer}); err == nil {
		t.Fatal("closed activation")
	}
	s, err = openTest(t,ctx,dir)
	must(t, err)
	defer s.Close()
	if err := s.Commit(ctx, TransferID{Transfer: transfer}); err == nil {
		t.Fatal("draft survived deactivation")
	}
	got, err := s.Get(ctx, id)
	must(t, err)
	if got != nil {
		t.Fatal("staged data persisted")
	}
}
