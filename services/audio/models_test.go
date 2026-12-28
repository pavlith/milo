package audio

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/pavlith/milo/services/data/blob"
)

func TestModelDownloadIntegrityAndAtomicPublication(t *testing.T) {
	content := bytes.Repeat([]byte{22}, 768<<10)
	sum := sha256.Sum256(content)
	spec := modelSpec{"tiny", int64(len(content)), hex.EncodeToString(sum[:])}
	for _, mode := range []string{"success", "wrong-digest", "cancelled", "existing"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			var files blob.Store
			spec := spec
			if mode == "wrong-digest" {
				spec.digest = strings.Repeat("0", 64)
			}
			if err := files.Register(ID, spec.metadata()); err != nil {
				t.Fatal(err)
			}
			if err := files.Start(root); err != nil {
				t.Fatal(err)
			}
			defer files.Stop()
			model := newLocalModels(&files)
			dir := filepath.Join(root, "audio", "models")
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Length", fmt.Sprint(len(content)))
				_, _ = w.Write(content)
			}))
			defer server.Close()
			if mode == "existing" {
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, spec.filename()), []byte("existing"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			reports := 0
			err := model.download(ctx, spec, server.URL, func(progress *float64) error {
				reports++
				if *progress <= 0 || *progress >= 1 {
					t.Fatalf("invalid progress: %f", *progress)
				}
				if mode == "cancelled" {
					cancel()
				}
				return nil
			})
			if reports == 0 {
				t.Fatal("no progress reported")
			}
			switch mode {
			case "success":
				if err != nil || model.status(spec) != "installed" {
					t.Fatalf("model unavailable: %v", err)
				}
			case "wrong-digest":
				if !errors.Is(err, errIntegrity) || model.status(spec) != "missing" {
					t.Fatalf("invalid file published: %v", err)
				}
			case "cancelled":
				if !errors.Is(err, context.Canceled) || model.status(spec) != "missing" {
					t.Fatalf("cancelled file published: %v", err)
				}
			case "existing":
				old, readErr := os.ReadFile(filepath.Join(dir, spec.filename()))
				if !errors.Is(err, errStorage) || readErr != nil || string(old) != "existing" {
					t.Fatalf("existing file replaced: %v", err)
				}
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range entries {
				if strings.HasPrefix(entry.Name(), ".download-") {
					t.Fatal("temporary download leaked")
				}
			}
		})
	}
}

func TestOfflineSessionRejectsRemoteAudioAndTranscribesLoopback(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/audio/transcriptions" {
			t.Error("unexpected route")
		}
		file, _, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		defer file.Close()
		defer r.MultipartForm.RemoveAll()
		header := make([]byte, 12)
		_, err = io.ReadFull(file, header)
		if err != nil || string(header[:4]) != "RIFF" || string(header[8:]) != "WAVE" {
			t.Error("input did not contain WAV")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"text":"local"}`)
	}))
	defer server.Close()
	w := newWorkbench(server.URL, "", "stt", "", "")
	c := w.Preferences()
	c.Realtime, c.TTS = "offline", "none"
	w.service.setRunningConfig(c)
	exerciseOffline(t, w, "ready")
	w.service.stop(t.Context())
	if requests.Load() != 1 {
		t.Fatalf("received %d loopback calls", requests.Load())
	}

	remote := newWorkbench("https://example.invalid", "key", "stt", "", "")
	c.Endpoint = "https://example.invalid"
	remote.service.setRunningConfig(c)
	exerciseOffline(t, remote, "error")
}

func exerciseOffline(t *testing.T, w *Workbench, first string) {
	t.Helper()
	id, err := w.StartVoice()
	if err != nil {
		t.Fatal(err)
	}
	defer w.CloseStream(id)
	event, err := w.ReadStream(t.Context(), id)
	if err != nil || event.Type != first {
		t.Fatalf("received %+v, %v", event, err)
	}
	if first != "ready" {
		return
	}
	frame := strings.Repeat("A", 12800)
	if err := w.SendVoice(t.Context(), id, frame, false); err != nil {
		t.Fatal(err)
	}
	if err := w.SendVoice(t.Context(), id, "", true); err != nil {
		t.Fatal(err)
	}
	event, err = w.ReadStream(t.Context(), id)
	if err != nil || event.Type != "final" || event.Text != "local" {
		t.Fatalf("received %+v, %v", event, err)
	}
}
