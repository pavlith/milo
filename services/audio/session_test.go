package audio

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestRealtimeTranscriptionProtocol(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("intent") != "transcription" || r.Header.Get("Authorization") != "Bearer sample" {
			t.Error("unexpected handshake")
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.CloseNow()
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		send := func(event map[string]any) {
			if err := wsjson.Write(ctx, conn, event); err != nil {
				t.Error(err)
			}
		}
		read := func(kind string) {
			var event map[string]any
			if err := wsjson.Read(ctx, conn, &event); err != nil || event["type"] != kind {
				t.Errorf("%s: %v", kind, err)
			}
		}
		send(map[string]any{"type": "session.created"})
		read("session.update")
		send(map[string]any{"type": "session.updated"})
		read("input_audio_buffer.append")
		read("input_audio_buffer.commit")
		send(map[string]any{"type": "conversation.item.input_audio_transcription.delta", "item_id": "turn", "delta": "he"})
		send(map[string]any{"type": "conversation.item.input_audio_transcription.completed", "item_id": "turn", "transcript": "hello"})
		send(map[string]any{"type": "input_audio_buffer.committed", "item_id": "turn"})
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	conn, err := dialRealtime(ctx, server.Client(), "ws"+strings.TrimPrefix(server.URL, "http")+"?intent=transcription", "sample", "device")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	if err := conn.configureTranscription(ctx, Config{RealtimeModel: "gpt-live-transcribe", Language: "en"}); err != nil {
		t.Fatal(err)
	}
	if err := conn.append(ctx, "AAAA"); err != nil {
		t.Fatal(err)
	}
	if err := conn.commit(ctx); err != nil {
		t.Fatal(err)
	}
	var events []StreamEvent
	if err := conn.readTranscription(ctx, func(event StreamEvent) error { events = append(events, event); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].Type != "partial" || events[1].Type != "final" || events[1].Text != "hello" {
		t.Fatal(events)
	}
}

type testVoiceInput struct{}

func (testVoiceInput) append(context.Context, string) error { return nil }
func (testVoiceInput) commit(context.Context) error         { return nil }

func TestVoiceSessionBoundariesAndConcurrentShutdown(t *testing.T) {
	w := newWorkbench("http://127.0.0.1:1", "", "", "", "")
	service := w.service
	ready, stopped := make(chan struct{}), make(chan struct{})
	id, err := service.startStream(func(_ Config, stream *stream) error {
		defer close(stopped)
		stream.mu.Lock()
		stream.input = testVoiceInput{}
		stream.mu.Unlock()
		close(ready)
		<-stream.ctx.Done()
		return stream.ctx.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	<-ready
	if _, err := w.StartVoice(); !errors.Is(err, errBusy) {
		t.Fatalf("duplicate session: %v", err)
	}
	if err := w.SendVoice(t.Context(), id, "", true); !errors.Is(err, errInvalid) {
		t.Fatalf("early commit: %v", err)
	}
	frame := base64.StdEncoding.EncodeToString(make([]byte, maxFrameBytes))
	if err := w.SendVoice(t.Context(), id, frame+"AAAA", false); !errors.Is(err, errInvalid) {
		t.Fatalf("oversized frame: %v", err)
	}
	var group sync.WaitGroup
	for range 20 {
		group.Go(func() { _ = w.SendVoice(t.Context(), id, frame, false) })
		group.Go(func() { _, _ = w.ReadStream(t.Context(), id) })
	}
	if err := service.stop(t.Context()); err != nil {
		t.Fatal(err)
	}
	group.Wait()
	<-stopped
	if _, err := w.ReadStream(t.Context(), id); !errors.Is(err, errSession) {
		t.Fatalf("stale handle: %v", err)
	}
}
