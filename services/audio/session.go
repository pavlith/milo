package audio

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"sync"
	"time"
)

const pcmRate = 24000
const maxTurnBytes = pcmRate * 2 * 35
const maxFrameBytes = 9600
const streamTimeout = 120 * time.Second

var errSession = errors.New("audio session is closed or unavailable")

type StreamEvent struct {
	Type  string
	Text  string
	Audio string
}

type stream struct {
	id         string
	ctx        context.Context
	cancel     context.CancelFunc
	events     chan StreamEvent
	mu         sync.Mutex
	input      voiceInput
	inputBytes int
	committed  bool
}

type voiceInput interface {
	append(context.Context, string) error
	commit(context.Context) error
}

func (s *Service) startStream(operation func(Config, *stream) error) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lifetime == nil || !s.config.Enabled {
		return "", errConfig
	}
	if s.stream != nil && s.stream.ctx.Err() == nil {
		return "", errBusy
	}
	ctx, cancel := context.WithTimeout(s.lifetime, streamTimeout)
	next := &stream{id: rand.Text(), ctx: ctx, cancel: cancel, events: make(chan StreamEvent, 16)}
	s.stream = next
	go func(c Config) {
		defer close(next.events)
		if err := operation(c, next); err != nil {
			_ = next.emit(StreamEvent{Type: "error"})
		}
	}(s.config)
	return next.id, nil
}

func (s *Service) findStream(id string) (*stream, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stream == nil || s.stream.id != id || s.stream.ctx.Err() != nil {
		return nil, errSession
	}
	return s.stream, nil
}

func (s *stream) emit(event StreamEvent) error {
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case s.events <- event:
		return nil
	case <-s.ctx.Done():
		return s.ctx.Err()
	case <-timer.C:
		return errBusy
	}
}

func (w *Workbench) StartVoice() (string, error) {
	return w.service.startStream(w.service.runTranscription)
}

func (w *Workbench) ReadStream(ctx context.Context, id string) (StreamEvent, error) {
	stream, err := w.service.findStream(id)
	if err != nil {
		return StreamEvent{}, err
	}
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case event, ok := <-stream.events:
		if !ok {
			return StreamEvent{Type: "closed"}, nil
		}
		return event, nil
	case <-stream.ctx.Done():
		return StreamEvent{}, errSession
	case <-ctx.Done():
		return StreamEvent{}, ctx.Err()
	case <-timer.C:
		return StreamEvent{Type: "waiting"}, nil
	}
}

func (w *Workbench) CloseStream(id string) {
	s := w.service
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stream != nil && s.stream.id == id {
		s.stream.cancel()
		s.stream = nil
	}
}

// SendVoice appends one bounded mono PCM16 frame or commits the single turn.
func (w *Workbench) SendVoice(ctx context.Context, id, encoded string, commit bool) error {
	stream, err := w.service.findStream(id)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	stream.mu.Lock()
	defer stream.mu.Unlock()
	if stream.input == nil || stream.committed {
		return errSession
	}
	ctx, release := combine(ctx, stream.ctx)
	defer release()
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	if commit {
		if stream.inputBytes < pcmRate/5*2 || encoded != "" {
			return errInvalid
		}
		stream.committed = true
		return stream.input.commit(ctx)
	}
	if len(encoded) > base64.StdEncoding.EncodedLen(maxFrameBytes) {
		return errInvalid
	}
	var frame [maxFrameBytes]byte
	n, err := base64.StdEncoding.Decode(frame[:], []byte(encoded))
	if err != nil || n == 0 || n%2 != 0 || n+stream.inputBytes > maxTurnBytes {
		return errInvalid
	}
	stream.inputBytes += n
	return stream.input.append(ctx, encoded)
}
