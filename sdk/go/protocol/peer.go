package protocol

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"
)

type message struct {
	Version string          `json:"jsonrpc"`
	ID      uint64          `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

type Handler func(context.Context, string, json.RawMessage) (any, *Error)

// Peer sends one UTF-8 JSON-RPC object per newline. The transport owner closes
// the underlying streams when Done closes.
type Peer struct {
	ctx     context.Context
	end     context.CancelCauseFunc
	write   chan []byte
	handler Handler
	next    atomic.Uint64
	mu      sync.Mutex
	pending map[uint64]chan message
	running map[uint64]context.CancelFunc
}

func NewPeer(parent context.Context, input io.Reader, output io.Writer, handler Handler) *Peer {
	ctx, end := context.WithCancelCause(parent)
	p := &Peer{ctx: ctx, end: end, write: make(chan []byte, 32), handler: handler,
		pending: make(map[uint64]chan message), running: make(map[uint64]context.CancelFunc)}
	go p.read(input)
	go p.flush(output)
	return p
}

func (p *Peer) Done() <-chan struct{} { return p.ctx.Done() }
func (p *Peer) Err() error            { return context.Cause(p.ctx) }

func (p *Peer) send(ctx context.Context, m message) error {
	m.Version = "2.0"
	data, err := json.Marshal(m)
	if err != nil || len(data) >= MaxMessage {
		return errors.New("cannot encode bounded RPC message")
	}
	select {
	case <-p.ctx.Done():
		return p.Err()
	case <-ctx.Done():
		return ctx.Err()
	case p.write <- append(data, '\n'):
		return nil
	}
}

func (p *Peer) Call(ctx context.Context, method string, params, result any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := p.Err(); err != nil {
		return err
	}
	data, err := json.Marshal(params)
	if err != nil {
		return err
	}
	id := p.next.Add(1)
	reply := make(chan message, 1)
	p.mu.Lock()
	if len(p.pending) == 32 {
		p.mu.Unlock()
		return &Error{Unavailable, "too many requests"}
	}
	p.pending[id] = reply
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		delete(p.pending, id)
		p.mu.Unlock()
	}()
	if err := p.send(ctx, message{ID: id, Method: method, Params: data}); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		// Cancellation must never block the caller behind an unresponsive peer.
		params, _ := json.Marshal(struct {
			ID uint64 `json:"id"`
		}{id})
		line, _ := json.Marshal(message{Version: "2.0", Method: "$/cancelRequest", Params: params})
		select {
		case p.write <- append(line, '\n'):
		default:
			p.end(errors.New("RPC output queue full during cancellation"))
		}
		return ctx.Err()
	case <-p.ctx.Done():
		return p.Err()
	case m := <-reply:
		if m.Error != nil {
			return m.Error
		}
		if result == nil {
			return nil
		}
		return Decode(m.Result, result)
	}
}

func (p *Peer) flush(output io.Writer) {
	for {
		select {
		case <-p.ctx.Done():
			return
		case line := <-p.write:
			if n, err := output.Write(line); err != nil || n != len(line) {
				p.end(io.ErrShortWrite)
				return
			}
		}
	}
}

func (p *Peer) read(input io.Reader) {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), MaxMessage)
	for p.ctx.Err() == nil && scanner.Scan() {
		var m message
		if err := Decode(scanner.Bytes(), &m); err != nil || m.Version != "2.0" || !p.receive(m) {
			p.end(errors.New("invalid JSON-RPC frame"))
			return
		}
	}
	if err := scanner.Err(); err != nil {
		p.end(fmt.Errorf("RPC framing: %w", err))
	} else {
		p.end(io.EOF)
	}
}

func (p *Peer) receive(m message) bool {
	if m.Method == "" {
		if m.ID == 0 || m.Params != nil || ((m.Result == nil) == (m.Error == nil)) {
			return false
		}
		p.mu.Lock()
		reply := p.pending[m.ID]
		delete(p.pending, m.ID)
		p.mu.Unlock()
		if reply != nil {
			reply <- m
		}
		return true
	}
	if m.Result != nil || m.Error != nil {
		return false
	}
	if m.Method == "$/cancelRequest" {
		var ref struct {
			ID uint64 `json:"id"`
		}
		if m.ID != 0 || Decode(m.Params, &ref) != nil || ref.ID == 0 {
			return false
		}
		p.mu.Lock()
		if cancel := p.running[ref.ID]; cancel != nil {
			cancel()
		}
		p.mu.Unlock()
		return true
	}
	if m.ID == 0 {
		return false
	}
	p.mu.Lock()
	if p.running[m.ID] != nil {
		p.mu.Unlock()
		return false
	}
	if len(p.running) == 32 {
		p.mu.Unlock()
		// Closing on overflow keeps the reader available to receive cancellation.
		return false
	}
	ctx, cancel := context.WithTimeout(p.ctx, 5*time.Second)
	p.running[m.ID] = cancel
	p.mu.Unlock()
	go p.dispatch(ctx, cancel, m)
	return true
}

func (p *Peer) dispatch(ctx context.Context, cancel context.CancelFunc, m message) {
	defer cancel()
	defer func() {
		p.mu.Lock()
		delete(p.running, m.ID)
		p.mu.Unlock()
	}()
	response := message{ID: m.ID}
	if p.handler == nil {
		response.Error = &Error{-32601, "method not found"}
	} else {
		value, failure := p.handler(ctx, m.Method, m.Params)
		response.Error = failure
		if failure == nil {
			data, err := json.Marshal(value)
			if err != nil || len(data) > MaxMessage-128 {
				response.Error = &Error{Internal, "result too large or invalid"}
			} else {
				response.Result = data
			}
		}
	}
	sendCtx, done := context.WithTimeout(p.ctx, time.Second)
	defer done()
	if err := p.send(sendCtx, response); err != nil {
		p.end(err)
	}
}
