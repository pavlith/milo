package audio

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const whisperRate = 16000
const localTimeout = 60 * time.Second

var localVoice = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_+\-]{0,63}$`)

type LocalEngines struct{ Whisper, FFmpeg, ESpeak, Supported bool }

func (w *Workbench) LocalEngines() LocalEngines {
	return LocalEngines{Supported: localRuntimeSupported(), Whisper: executable("whisper-cli"), FFmpeg: executable("ffmpeg"), ESpeak: executable("espeak-ng")}
}

func executable(name string) bool { _, err := exec.LookPath(name); return err == nil }

var ffmpegFormats = map[string]string{
	"webm": "matroska", "ogg": "ogg", "wav": "wav", "m4a": "mov", "mp3": "mp3", "flac": "flac",
}

func (s *Service) localTranscribe(ctx context.Context, config Config, data []byte, contentType string) (string, error) {
	if !localRuntimeSupported() || s.models.dir == "" {
		return "", errConfig
	}
	ctx, cancel := context.WithTimeout(ctx, localTimeout)
	defer cancel()
	spec, release, err := s.models.lock(config.STTModel)
	if err != nil {
		return "", err
	}
	defer release()
	if s.models.status(spec) != "installed" {
		return "", errConfig
	}
	path := s.models.path(spec)
	file, err := os.Open(path)
	if err != nil {
		return "", errStorage
	}
	err = verifyModel(ctx, file, spec, io.Discard, nil)
	file.Close()
	if err != nil {
		return "", err
	}
	format := ffmpegFormats[extension(contentType)]
	if format == "" {
		return "", errInvalid
	}
	pcm, err := runEngine(ctx, "ffmpeg", bytes.NewReader(data), whisperRate*2*60,
		"-hide_banner", "-loglevel", "error", "-nostdin", "-protocol_whitelist", "pipe",
		"-f", format, "-i", "pipe:0", "-map", "0:a:0", "-t", "60", "-ac", "1",
		"-ar", strconv.Itoa(whisperRate), "-f", "s16le", "pipe:1")
	if err != nil {
		return "", err
	}
	language := config.Language
	if language == "" {
		language = "auto"
	}
	// A dash input also becomes the default output name. Set a basename to
	// retain the CLI's stdout segment callback. No file format is enabled.
	out, err := runEngine(ctx, "whisper-cli", bytes.NewReader(wavePCM(pcm, whisperRate)), maxTranscript,
		"-m", path, "-f", "-", "-l", language, "-t", strconv.Itoa(min(runtime.NumCPU(), 4)), "-ng", "-np", "-nt", "-of", "milo")
	if err != nil {
		return "", err
	}
	text := strings.TrimSpace(string(out))
	if len(text) > maxText {
		return "", errProvider
	}
	return text, nil
}

func localSpeak(ctx context.Context, config Config, text string) (Speech, error) {
	if !localRuntimeSupported() || !localVoice.MatchString(config.Voice) {
		return Speech{}, errConfig
	}
	ctx, cancel := context.WithTimeout(ctx, localTimeout)
	defer cancel()
	data, err := runEngine(ctx, "espeak-ng", strings.NewReader(text), maxSpeech,
		"--stdin", "--stdout", "-b", "1", "-v", config.Voice)
	if err != nil {
		return Speech{}, err
	}
	// eSpeak writes a placeholder length to a non-seekable output stream.
	if len(data) < 44 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" || string(data[36:40]) != "data" {
		return Speech{}, errProvider
	}
	binary.LittleEndian.PutUint32(data[4:8], uint32(len(data)-8))
	binary.LittleEndian.PutUint32(data[40:44], uint32(len(data)-44))
	return Speech{Data: base64.StdEncoding.EncodeToString(data), ContentType: "audio/wav"}, nil
}

func runEngine(ctx context.Context, binary string, input io.Reader, limit int, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, binary, args...)
	command.WaitDelay = time.Second
	command.Stdin = input
	command.Stderr = io.Discard
	command.Env = []string{"LANG=C.UTF-8"}
	// Retain platform process-loading requirements without exporting provider secrets.
	for _, key := range []string{"SystemRoot", "WINDIR", "TEMP", "TMP", "TMPDIR"} {
		if value, ok := os.LookupEnv(key); ok {
			command.Env = append(command.Env, key+"="+value)
		}
	}
	output := &engineOutput{limit: limit}
	command.Stdout = output
	err := command.Run()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if errors.Is(err, exec.ErrNotFound) {
		return nil, errConfig
	}
	if err != nil || output.buffer.Len() == 0 {
		return nil, errProvider
	}
	return output.buffer.Bytes(), nil
}

type engineOutput struct {
	buffer bytes.Buffer
	limit  int
}

func (w *engineOutput) Write(p []byte) (int, error) {
	if w.buffer.Len()+len(p) > w.limit {
		return 0, errProvider
	}
	return w.buffer.Write(p)
}

// offlineVoice buffers one bounded turn using the same lifecycle and PCM
// boundary as live transcription. Only explicitly local transports are used.
type offlineVoice struct {
	bytes     []byte
	committed chan []byte
}

func (v *offlineVoice) append(ctx context.Context, encoded string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return errInvalid
	}
	v.bytes = append(v.bytes, data...)
	return nil
}
func (v *offlineVoice) commit(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case v.committed <- v.bytes:
		v.bytes = nil
		return nil
	}
}

func (s *Service) offlineTranscription(c Config, stream *stream) error {
	base, loopback, ok := resolve(c, c.STT)
	if c.STT != "whisper" && (!ok || !loopback || base == "") {
		return errConfig
	}
	if c.AutoSpeak && c.TTS != "espeak" {
		if _, local, valid := resolve(c, c.TTS); !valid || !local {
			return errConfig
		}
	}
	input := &offlineVoice{committed: make(chan []byte, 1)}
	stream.mu.Lock()
	stream.input = input
	stream.mu.Unlock()
	if err := stream.emit(StreamEvent{Type: "ready"}); err != nil {
		return err
	}
	select {
	case <-stream.ctx.Done():
		return stream.ctx.Err()
	case pcm := <-input.committed:
		text, err := s.transcribe(stream.ctx, c, wavePCM(pcm, pcmRate), "audio/wav")
		if err != nil {
			return err
		}
		return stream.emit(StreamEvent{Type: "final", Text: text})
	}
}
