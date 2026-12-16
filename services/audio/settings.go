package audio

import (
	"encoding/json"
	"math"
	"os"
	"regexp"
	"strings"
	"unicode"
)

const configID = ID + ".preferences"

type Config struct {
	Enabled                                             bool
	Input, Output                                       string
	Volume, Rate                                        float64
	EchoCancellation, NoiseSuppression, AutoGainControl bool
	Endpoint                                            string
	STT, STTModel, Language                             string
	TTS, TTSModel, Voice                                string
	Realtime, RealtimeModel                             string
	AutoSpeak                                           bool
}

func defaults() Config {
	c := Config{
		Volume: 1, Rate: 1, EchoCancellation: true, NoiseSuppression: true, AutoGainControl: true,
		STT: "none", TTS: "none", Realtime: "none", RealtimeModel: "gpt-live-transcribe",
		Endpoint: strings.TrimSpace(os.Getenv("MILO_AUDIO_BASE_URL")),
		STTModel: strings.TrimSpace(os.Getenv("MILO_AUDIO_TRANSCRIPTION_MODEL")),
		TTSModel: strings.TrimSpace(os.Getenv("MILO_AUDIO_SPEECH_MODEL")),
		Voice:    strings.TrimSpace(os.Getenv("MILO_AUDIO_VOICE")),
	}
	id := "openai"
	if c.Endpoint != "" && c.Endpoint != openAIBase {
		id = "compatible"
	}
	if c.STTModel != "" {
		c.STT = id
	}
	if c.TTSModel != "" && c.Voice != "" {
		c.TTS = id
	}
	c.Enabled = c.STT != "none" || c.TTS != "none"
	if !validConfig(c) {
		c.Enabled, c.Endpoint = false, ""
		c.STT, c.TTS, c.STTModel, c.TTSModel, c.Voice = "none", "none", "", "", ""
	}
	return c
}

func bounded(s string, n int) bool { return strings.TrimSpace(s) != "" && len(s) <= n }

func validField(s string, max int) bool {
	return len(s) <= max && !strings.ContainsFunc(s, unicode.IsControl)
}

var languageCode = regexp.MustCompile(`^[a-z]{2}$`)

func validConfig(c Config) bool {
	if math.IsNaN(c.Volume) || math.IsNaN(c.Rate) || c.Volume < 0 || c.Volume > 1 || c.Rate < .5 || c.Rate > 2 {
		return false
	}
	for _, field := range []string{c.Input, c.Output, c.STTModel, c.TTSModel, c.Voice, c.RealtimeModel} {
		if !validField(field, 200) {
			return false
		}
	}
	if (c.Language != "" && !languageCode.MatchString(c.Language)) ||
		!registry.supports(c.STT, stt) || !registry.supports(c.TTS, tts) || !registry.supports(c.Realtime, realtime) {
		return false
	}
	if c.Endpoint != "" {
		_, _, ok := validateEndpoint(c.Endpoint)
		return ok
	}
	return true
}

func encodeConfig(c Config) string {
	body, _ := json.Marshal(c)
	return string(body)
}
