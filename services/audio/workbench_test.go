package audio

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newWorkbench(base, key, transcription, speech, voice string) *Workbench {
	c := defaults()
	c.Enabled = true
	c.Endpoint, c.STT, c.TTS = base, "compatible", "compatible"
	c.STTModel, c.TTSModel, c.Voice = transcription, speech, voice
	s, err := New(nil, nil, "", nil)
	if err != nil {
		panic(err)
	}
	s.useEnvironment(base, key)
	s.running = true
	s.setRunningConfig(c)
	return NewWorkbench(s)
}

func TestAudioTransport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("unexpected request")
		}
		switch r.URL.Path {
		case "/v1/audio/transcriptions":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Error(err)
				w.WriteHeader(400)
				return
			}
			defer r.MultipartForm.RemoveAll()
			f, header, err := r.FormFile("file")
			if err != nil {
				t.Error(err)
				w.WriteHeader(400)
				return
			}
			defer f.Close()
			data, _ := io.ReadAll(f)
			if header.Filename != "recording.webm" || string(data) != "test audio" || r.FormValue("model") != "gpt-transcribe" {
				t.Error("unexpected transcription payload")
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"text":"  hello  "}`)
		case "/v1/audio/speech":
			var payload map[string]string
			if json.NewDecoder(r.Body).Decode(&payload) != nil || payload["input"] != "hello" ||
				payload["voice"] != "test-voice" || payload["model"] != "test-speech" || payload["response_format"] != "mp3" {
				t.Error("unexpected speech payload")
			}
			w.Header().Set("Content-Type", "audio/mpeg")
			_, _ = io.WriteString(w, "test mp3")
		default:
			t.Error("unexpected path")
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	service := newWorkbench(server.URL+"/v1", "test-key", "gpt-transcribe", "test-speech", "test-voice")
	if !service.Diagnostics().Transcription.Ready || !service.Diagnostics().Speech.Ready {
		t.Fatal("configured capabilities missing")
	}
	text, err := service.Transcribe(t.Context(), base64.StdEncoding.EncodeToString([]byte("test audio")), "audio/webm;codecs=opus")
	if err != nil || text != "hello" {
		t.Fatalf("transcribe: %q, %v", text, err)
	}
	data, err := service.Speak(t.Context(), "hello")
	if err != nil || data.Data != base64.StdEncoding.EncodeToString([]byte("test mp3")) {
		t.Fatalf("speak: %q, %v", data, err)
	}
}

func TestAudioRejectsUnsafeConfigAndInput(t *testing.T) {
	for _, base := range []string{"http://example.org/v1", "https://user@example.org/v1", "https://example.org/v1?key=x", "https://example.org/v1#x"} {
		s := newWorkbench(base, "key", "stt", "tts", "voice")
		if s.Diagnostics().Transcription.Ready || s.Diagnostics().Speech.Ready {
			t.Errorf("unsafe endpoint accepted: %s", base)
		}
	}
	if newWorkbench("https://example.org/v1", "", "stt", "", "").Diagnostics().Transcription.Ready {
		t.Fatal("remote endpoint without key accepted")
	}
	s := newWorkbench("http://localhost:1/v1", "", "stt", "tts", "voice")
	for _, input := range []string{"", "?", strings.Repeat("a", base64.StdEncoding.EncodedLen(maxAudio)+1)} {
		if _, err := s.Transcribe(t.Context(), input, "audio/webm"); !errors.Is(err, errInvalid) {
			t.Errorf("invalid input accepted: %v", err)
		}
	}
	if _, err := s.Transcribe(t.Context(), "YQ==", "text/html"); !errors.Is(err, errInvalid) {
		t.Fatal(err)
	}
	if _, err := s.Speak(t.Context(), strings.Repeat("x", maxText+1)); !errors.Is(err, errInvalid) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.Speak(ctx, "hello"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestAudioRejectsRedirectAndOversizedResponse(t *testing.T) {
	for _, redirect := range []bool{false, true} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if redirect {
				http.Redirect(w, r, "/redirected", http.StatusTemporaryRedirect)
				return
			}
			w.Header().Set("Content-Type", "audio/mpeg")
			_, _ = io.WriteString(w, strings.Repeat("a", maxSpeech+1))
		}))
		s := newWorkbench(server.URL, "", "", "tts", "voice")
		if _, err := s.Speak(t.Context(), "hello"); !errors.Is(err, errProvider) {
			t.Errorf("unexpected response: %v", err)
		}
		server.Close()
	}
}
