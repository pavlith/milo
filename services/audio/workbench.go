// Package audio provides explicitly configured, bounded audio transport for Milo.
package audio

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	maxAudio      = 8 << 20
	maxText       = 16000
	maxSpeech     = 4 << 20
	maxTranscript = 128 << 10
)

var (
	errInvalid  = errors.New("invalid audio request")
	errConfig   = errors.New("audio provider is not configured")
	errProvider = errors.New("audio provider request failed")
	errBusy     = errors.New("audio provider is busy")
)

type Workbench struct {
	base, key, transcriptionModel, speechModel, voice string
	client                                            *http.Client
	slots                                             chan struct{}
}

// Audio is opt-in and does not reuse ChatGPT account tokens or silently fall
// back to the text provider. A compatible endpoint can also be hosted locally.
func NewWorkbench() *Workbench {
	base := strings.TrimSpace(os.Getenv("MILO_AUDIO_BASE_URL"))
	if base == "" {
		base = "https://api.openai.com/v1"
	}
	return newWorkbench(base, os.Getenv("MILO_AUDIO_API_KEY"),
		os.Getenv("MILO_AUDIO_TRANSCRIPTION_MODEL"), os.Getenv("MILO_AUDIO_SPEECH_MODEL"), os.Getenv("MILO_AUDIO_VOICE"))
}

func newWorkbench(base, key, transcription, speech, voice string) *Workbench {
	key = strings.TrimSpace(key)
	u, err := url.Parse(base)
	if err != nil || u.ForceQuery || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		base = ""
	} else {
		ip := net.ParseIP(u.Hostname())
		local := strings.EqualFold(u.Hostname(), "localhost") || (ip != nil && ip.IsLoopback())
		if (u.Scheme != "https" && !(u.Scheme == "http" && local)) || (!local && key == "") {
			base = ""
		} else {
			base = strings.TrimRight(u.String(), "/")
		}
	}
	return &Workbench{
		base: base, key: key, transcriptionModel: strings.TrimSpace(transcription),
		speechModel: strings.TrimSpace(speech), voice: strings.TrimSpace(voice),
		client: &http.Client{Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		slots:  make(chan struct{}, 2),
	}
}

func bounded(s string, n int) bool { return strings.TrimSpace(s) != "" && len(s) <= n }

func (w *Workbench) CanTranscribe() bool {
	return w.base != "" && bounded(w.transcriptionModel, 200)
}

func (w *Workbench) CanSpeak() bool {
	return w.base != "" && bounded(w.speechModel, 200) && bounded(w.voice, 100)
}

func (w *Workbench) acquire(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case w.slots <- struct{}{}:
		return nil
	default:
		return errBusy
	}
}

func (w *Workbench) request(ctx context.Context, path, contentType string, body io.Reader, limit int64, accept string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.base+path, body)
	if err != nil {
		return nil, errProvider
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", accept)
	if w.key != "" {
		req.Header.Set("Authorization", "Bearer "+w.key)
	}
	resp, err := w.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errProvider
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errProvider
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil || len(data) == 0 || int64(len(data)) > limit {
		return nil, errProvider
	}
	media, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || (media != accept && !(accept == "audio/mpeg" && media == "application/octet-stream")) {
		return nil, errProvider
	}
	return data, nil
}

func extension(contentType string) string {
	media, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return ""
	}
	switch media {
	case "audio/webm":
		return "webm"
	case "audio/ogg":
		return "ogg"
	case "audio/wav", "audio/x-wav":
		return "wav"
	case "audio/mp4":
		return "m4a"
	case "audio/mpeg":
		return "mp3"
	case "audio/flac":
		return "flac"
	default:
		return ""
	}
}

// Transcribe accepts a completed user recording. It returns an editable
// transcript only; it cannot send a chat message or invoke workspace tools.
func (w *Workbench) Transcribe(ctx context.Context, encoded, contentType string) (string, error) {
	if !w.CanTranscribe() {
		return "", errConfig
	}
	if len(contentType) > 160 {
		return "", errInvalid
	}
	ext := extension(contentType)
	if ext == "" || len(encoded) == 0 || len(encoded) > base64.StdEncoding.EncodedLen(maxAudio) {
		return "", errInvalid
	}
	if err := w.acquire(ctx); err != nil {
		return "", err
	}
	defer func() { <-w.slots }()
	audio, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(audio) == 0 || len(audio) > maxAudio {
		return "", errInvalid
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "recording."+ext)
	if err != nil {
		return "", errProvider
	}
	if _, err := part.Write(audio); err != nil {
		return "", errProvider
	}
	if writer.WriteField("model", w.transcriptionModel) != nil ||
		writer.WriteField("response_format", "json") != nil || writer.Close() != nil {
		return "", errProvider
	}
	data, err := w.request(ctx, "/audio/transcriptions", writer.FormDataContentType(), &body, maxTranscript, "application/json")
	if err != nil {
		return "", err
	}
	var result struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(data, &result) != nil || len(result.Text) > maxText {
		return "", errProvider
	}
	return strings.TrimSpace(result.Text), nil
}

// Speak synthesizes explicit text using a separately selected compatible model.
// The result is base64 MP3, not a persisted file or a background playback task.
func (w *Workbench) Speak(ctx context.Context, text string) (string, error) {
	if !w.CanSpeak() {
		return "", errConfig
	}
	if !bounded(text, maxText) {
		return "", errInvalid
	}
	if err := w.acquire(ctx); err != nil {
		return "", err
	}
	defer func() { <-w.slots }()
	payload, err := json.Marshal(map[string]string{
		"model": w.speechModel, "voice": w.voice, "input": text, "response_format": "mp3",
	})
	if err != nil {
		return "", errInvalid
	}
	data, err := w.request(ctx, "/audio/speech", "application/json", bytes.NewReader(payload), maxSpeech, "audio/mpeg")
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}
