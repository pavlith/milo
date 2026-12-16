package audio

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/pavlith/milo/services/settings"
	"github.com/zalando/go-keyring"
)

type Workbench struct{ service *Service }

func NewWorkbench(service *Service) *Workbench { return &Workbench{service} }

func (w *Workbench) Preferences() Config {
	c, _ := w.service.settingsSnapshot()
	return c
}

func (w *Workbench) SavePreferences(config Config) error {
	if !validConfig(config) {
		return errInvalid
	}
	w.service.settingsMu.Lock()
	defer w.service.settingsMu.Unlock()
	return w.service.settings.Set(ID, configID, settings.Value{Text: encodeConfig(config)})
}

func (w *Workbench) Providers() []ProviderSpec { return append([]ProviderSpec(nil), registry...) }

type Capability struct {
	Ready, Local bool
	Status       string
}

type Diagnostics struct{ Transcription, Speech, Realtime Capability }

func (w *Workbench) Diagnostics() Diagnostics {
	c, life := w.service.settingsSnapshot()
	ready := func(id string, configured bool) Capability {
		base, local, ok := resolve(c, id)
		switch {
		case life == nil || !c.Enabled || id == "none":
			return Capability{Status: "disabled"}
		case !ok || !configured:
			return Capability{Local: local, Status: "configuration"}
		}
		if _, err := w.service.key(base, local); err != nil {
			if errors.Is(err, errVault) {
				return Capability{Local: local, Status: "vault"}
			}
			return Capability{Local: local, Status: "credential"}
		}
		return Capability{Ready: true, Local: local, Status: "ready"}
	}
	transcription := ready(c.STT, bounded(c.STTModel, 200))
	speech := ready(c.TTS, bounded(c.TTSModel, 200) && bounded(c.Voice, 200) && (c.TTS != "openai" || strings.HasPrefix(c.TTSModel, "gpt-realtime-")))
	if c.Enabled && life != nil {
		engines := w.LocalEngines()
		if c.STT == "whisper" {
			transcription = Capability{Local: true, Status: "engine"}
			if engines.Supported && engines.Whisper && engines.FFmpeg {
				transcription.Status = "model"
				for _, spec := range modelCatalog {
					if spec.id == c.STTModel && w.service.models.status(spec) == "installed" {
						transcription.Ready, transcription.Status = true, "ready"
					}
				}
			}
		}
		if c.TTS == "espeak" {
			speech = Capability{Local: true, Status: "engine"}
			if engines.Supported && engines.ESpeak {
				speech.Status = "configuration"
				if localVoice.MatchString(c.Voice) {
					speech.Ready, speech.Status = true, "ready"
				}
			}
		}
	}
	live := ready(c.Realtime, c.RealtimeModel == "gpt-live-transcribe")
	if c.Realtime == "offline" && c.Enabled && life != nil {
		live = Capability{Local: true, Status: "offline"}
		if transcription.Local && transcription.Ready && (!c.AutoSpeak || (speech.Local && speech.Ready)) {
			live.Ready, live.Status = true, "ready"
		}
	}
	return Diagnostics{Transcription: transcription, Speech: speech, Realtime: live}
}

// StoreCredential binds the secret to the profile and a validated endpoint.
func (w *Workbench) StoreCredential(provider, endpoint, secret string) error {
	base, _, ok := resolve(Config{Endpoint: endpoint}, provider)
	secret = strings.TrimSpace(secret)
	if !ok || !validField(secret, 1024) {
		return errInvalid
	}
	account := w.service.credentialID(base)
	var err error
	if secret == "" {
		err = keyring.Delete(vault, account)
	} else {
		err = keyring.Set(vault, account, secret)
	}
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return errVault
	}
	return nil
}

// Probe tests connectivity only. Compatible servers may omit model listing.
func (w *Workbench) Probe(ctx context.Context, provider string) (string, error) {
	c, ctx, done, err := w.service.operation(ctx)
	if err != nil {
		return "", err
	}
	defer done()
	p, err := w.service.compatible(c, provider)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.base+"/models", nil)
	if err != nil {
		return "", errInvalid
	}
	if p.key != "" {
		req.Header.Set("Authorization", "Bearer "+p.key)
	}
	res, err := p.client.Do(req)
	if err != nil {
		return "", errProvider
	}
	res.Body.Close()
	switch {
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		return "credential", nil
	case res.StatusCode >= 200 && res.StatusCode < 300:
		return "ready", nil
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusMethodNotAllowed:
		return "reachable", nil
	default:
		return "", errProvider
	}
}

func (w *Workbench) Transcribe(ctx context.Context, encoded, contentType string) (string, error) {
	if len(encoded) == 0 || len(encoded) > base64.StdEncoding.EncodedLen(maxAudio) ||
		len(contentType) > 160 || extension(contentType) == "" {
		return "", errInvalid
	}
	c, ctx, done, err := w.service.operation(ctx)
	if err != nil {
		return "", err
	}
	defer done()
	if !bounded(c.STTModel, 200) {
		return "", errConfig
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) == 0 || len(data) > maxAudio {
		return "", errInvalid
	}
	return w.service.transcribe(ctx, c, data, contentType)
}

func (s *Service) transcribe(ctx context.Context, c Config, data []byte, contentType string) (string, error) {
	if c.STT == "whisper" {
		return s.localTranscribe(ctx, c, data, contentType)
	}
	provider, err := s.compatible(c, c.STT)
	if err != nil {
		return "", err
	}
	return provider.transcribe(ctx, data, contentType)
}

type Speech struct{ Data, ContentType string }

func (w *Workbench) Speak(ctx context.Context, text string) (Speech, error) {
	return w.speak(ctx, text, false)
}

func (w *Workbench) SpeakLocal(ctx context.Context, text string) (Speech, error) {
	return w.speak(ctx, text, true)
}

func (w *Workbench) speak(ctx context.Context, text string, localOnly bool) (Speech, error) {
	if !bounded(text, maxText) {
		return Speech{}, errInvalid
	}
	c, ctx, done, err := w.service.operation(ctx)
	if err != nil {
		return Speech{}, err
	}
	defer done()
	if c.TTS == "espeak" {
		return localSpeak(ctx, c, text)
	}
	if localOnly {
		if _, local, valid := resolve(c, c.TTS); !valid || !local {
			return Speech{}, errConfig
		}
	}
	if !bounded(c.TTSModel, 200) || !bounded(c.Voice, 200) {
		return Speech{}, errConfig
	}
	if c.TTS == "openai" {
		var pcm []byte
		ctx, cancel := context.WithTimeout(ctx, streamTimeout)
		defer cancel()
		if err := w.service.realtimeSpeech(ctx, c, text, func(chunk []byte) error {
			pcm = append(pcm, chunk...)
			return nil
		}); err != nil {
			return Speech{}, err
		}
		return Speech{Data: base64.StdEncoding.EncodeToString(wavePCM(pcm, pcmRate)), ContentType: "audio/wav"}, nil
	}
	p, err := w.service.compatible(c, c.TTS)
	if err != nil {
		return Speech{}, err
	}
	return p.speak(ctx, text)
}

func (s *Service) UseDevelopmentEnvironment() {
	endpoint := s.initial.Endpoint
	if endpoint == "" {
		endpoint = openAIBase
	}
	s.useEnvironment(endpoint, os.Getenv("MILO_AUDIO_API_KEY"))
}
