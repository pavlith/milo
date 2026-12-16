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
	"net/http"
	"strings"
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

type compatibleProvider struct {
	base, key, transcriptionModel, speechModel, voice, language string
	client                                                      *http.Client
}

func (w *compatibleProvider) request(ctx context.Context, path, contentType string, body io.Reader, limit int64, accept string) ([]byte, error) {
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

func (w *compatibleProvider) transcribe(ctx context.Context, audio []byte, contentType string) (string, error) {
	if len(contentType) > 160 {
		return "", errInvalid
	}
	ext := extension(contentType)
	if ext == "" {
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
		writer.WriteField("response_format", "json") != nil ||
		(w.language != "" && writer.WriteField("language", w.language) != nil) || writer.Close() != nil {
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

func (w *compatibleProvider) speak(ctx context.Context, text string) (Speech, error) {
	payload, err := json.Marshal(map[string]string{
		"model": w.speechModel, "voice": w.voice, "input": text, "response_format": "mp3",
	})
	if err != nil {
		return Speech{}, errInvalid
	}
	data, err := w.request(ctx, "/audio/speech", "application/json", bytes.NewReader(payload), maxSpeech, "audio/mpeg")
	if err != nil {
		return Speech{}, err
	}
	return Speech{Data: base64.StdEncoding.EncodeToString(data), ContentType: "audio/mpeg"}, nil
}
