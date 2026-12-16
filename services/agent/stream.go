package agent

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"strings"
)

const (
	maxStreams = 4
	maxStreamResponse = 2 << 20 // SSE framing adds overhead for each token.
)

func validStreamID(id string) bool {
	if len(id) != 32 || strings.ToLower(id) != id {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

func (w *Workbench) beginStream(id string) bool {
	w.streamMu.Lock()
	defer w.streamMu.Unlock()
	if _, exists := w.streams[id]; exists || len(w.streams) >= maxStreams {
		return false
	}
	if w.streams == nil {
		w.streams = make(map[string]string)
	}
	w.streams[id] = ""
	return true
}

func (w *Workbench) publishStream(id, text string) {
	w.streamMu.Lock()
	defer w.streamMu.Unlock()
	if _, exists := w.streams[id]; exists {
		w.streams[id] = text
	}
}

func (w *Workbench) endStream(id string) {
	w.streamMu.Lock()
	defer w.streamMu.Unlock()
	delete(w.streams, id)
}

func (w *Workbench) PollStream(id string) string {
	if !validStreamID(id) {
		return ""
	}
	w.streamMu.Lock()
	defer w.streamMu.Unlock()
	return w.streams[id]
}

// Only visible assistant text is published. Tool fragments and provider
// reasoning remain internal until a complete, validated reply is returned.
type streamChunk struct {
	Error json.RawMessage `json:"error"`
	Choices []struct {
		Index int `json:"index"`
		FinishReason string `json:"finish_reason"`
		Delta struct {
			Role string `json:"role"`
			Content string `json:"content"`
			ToolCalls []struct {
				Index int `json:"index"`
				ID string `json:"id"`
				Type string `json:"type"`
				Function functionCall `json:"function"`
			} `json:"tool_calls"`
		} `json:"delta"`
	} `json:"choices"`
}

type streamReply struct {
	message
	finish string
}

func (s *streamReply) add(data string, publish func(string)) error {
	var chunk streamChunk
	if json.Unmarshal([]byte(data), &chunk) != nil || (len(chunk.Error) > 0 && string(chunk.Error) != "null") || len(chunk.Choices) > 1 {
		return errProvider
	}
	if len(chunk.Choices) == 0 {
		return nil
	}
	choice := chunk.Choices[0]
	delta := choice.Delta
	if s.finish != "" || choice.Index != 0 || (delta.Role != "" && delta.Role != "assistant") || len(delta.ToolCalls) > 1 {
		return errProvider
	}
	if len(s.Content)+len(delta.Content) > 16000 {
		return errProvider
	}
	if len(delta.ToolCalls) == 1 {
		part := delta.ToolCalls[0]
		if part.Index != 0 || (part.Type != "" && part.Type != "function") {
			return errProvider
		}
		if len(s.ToolCalls) == 0 {
			s.ToolCalls = []toolCall{{Type: "function"}}
		}
		call := &s.ToolCalls[0]
		if len(call.ID)+len(part.ID) > 200 || len(call.Function.Name)+len(part.Function.Name) > 128 ||
			len(call.Function.Arguments)+len(part.Function.Arguments) > 8192 {
			return errProvider
		}
		call.ID += part.ID
		call.Function.Name += part.Function.Name
		call.Function.Arguments += part.Function.Arguments
	}
	if choice.FinishReason != "" {
		switch choice.FinishReason {
		case "stop":
			if len(s.ToolCalls) != 0 {
				return errProvider
			}
		case "tool_calls":
			if len(s.ToolCalls) != 1 {
				return errProvider
			}
		default:
			return errProvider
		}
		s.finish = choice.FinishReason
	}
	if delta.Content != "" {
		s.Content += delta.Content
		publish(s.Content)
	}
	return nil
}

// readStream consumes bounded SSE events, including multiline data fields.
// A disconnected stream is not a successful completion, even if a tool's
// arguments happen to be valid JSON. The provider must finish and send DONE.
func readStream(ctx context.Context, body io.Reader, publish func(string)) (message, error) {
	limited := &io.LimitedReader{R: body, N: maxStreamResponse + 1}
	scanner := bufio.NewScanner(limited)
	scanner.Buffer(make([]byte, 4096), maxResponse)
	reply := streamReply{message: message{Role: "assistant"}}
	var event strings.Builder
	var hasData bool
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return message{}, err
		}
		if limited.N <= 0 {
			return message{}, errProvider
		}
		line := scanner.Text()
		if line == "" {
			if !hasData {
				continue
			}
			data := event.String()
			event.Reset()
			hasData = false
			if strings.TrimSpace(data) == "[DONE]" {
				if reply.finish == "" {
					return message{}, errProvider
				}
				return reply.message, nil
			}
			if err := reply.add(data, publish); err != nil {
				return message{}, err
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		field, value, _ := strings.Cut(line, ":")
		value = strings.TrimPrefix(value, " ")
		if field == "event" && value == "error" {
			return message{}, errProvider
		}
		if field == "data" {
			if hasData {
				event.WriteByte('\n')
			}
			event.WriteString(value)
			hasData = true
		}
	}
	if err := ctx.Err(); err != nil {
		return message{}, err
	}
	return message{}, errProvider
}
