package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func subscriptionPayload(input completion, prompt string) map[string]any {
	items := make([]map[string]any, 0, len(input.Messages)*2)
	for _, m := range input.Messages {
		if m.Role == "tool" {
			items = append(items, map[string]any{"type": "function_call_output", "call_id": m.ToolCallID, "output": m.Content})
			continue
		}
		if m.Content != "" || m.Role == "user" {
			items = append(items, map[string]any{"role": m.Role, "content": m.Content})
		}
		for _, call := range m.ToolCalls {
			items = append(items, map[string]any{"type": "function_call", "namespace": "milo", "call_id": call.ID, "name": call.Function.Name, "arguments": call.Function.Arguments})
		}
	}
	functions := make([]map[string]any, 0)
	for _, tool := range tools(input.Mode) {
		f := tool["function"].(map[string]any)
		functions = append(functions, map[string]any{"type": "function", "name": f["name"], "description": f["description"], "parameters": f["parameters"], "strict": false})
	}
	return map[string]any{"model": input.Model, "instructions": prompt, "input": items, "store": false, "stream": true,
		"parallel_tool_calls": false, "tools": []map[string]any{{"type": "namespace", "name": "milo", "description": "Milo workspace operations with user confirmation.", "tools": functions}}}
}

type responseOutput struct {
	Type      string `json:"type"`
	Role      string `json:"role"`
	Status    string `json:"status"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	CallID    string `json:"call_id"`
	Arguments string `json:"arguments"`
	Content   []struct {
		Type    string `json:"type"`
		Text    string `json:"text"`
		Refusal string `json:"refusal"`
	} `json:"content"`
}
type responseEvent struct {
	Type     string `json:"type"`
	Delta    string `json:"delta"`
	Response struct {
		Status string           `json:"status"`
		Output []responseOutput `json:"output"`
	} `json:"response"`
}

func readSubscriptionStream(ctx context.Context, body io.Reader, publish func(string)) (message, error) {
	limited := &io.LimitedReader{R: body, N: maxStreamResponse + 1}
	scanner := bufio.NewScanner(limited)
	scanner.Buffer(make([]byte, 4096), maxStreamResponse)
	var event strings.Builder
	var text strings.Builder
	for scanner.Scan() {
		if ctx.Err() != nil {
			return message{}, ctx.Err()
		}
		if limited.N <= 0 {
			return message{}, errProvider
		}
		line := scanner.Text()
		if line != "" {
			field, value, _ := strings.Cut(line, ":")
			if field == "data" {
				if event.Len() > 0 {
					event.WriteByte('\n')
				}
				event.WriteString(strings.TrimPrefix(value, " "))
			}
			continue
		}
		if event.Len() == 0 {
			continue
		}
		data := event.String()
		event.Reset()
		if strings.TrimSpace(data) == "[DONE]" {
			return message{}, errProvider
		}
		var e responseEvent
		if json.Unmarshal([]byte(data), &e) != nil || e.Type == "" {
			return message{}, errProvider
		}
		switch e.Type {
		case "response.output_text.delta", "response.refusal.delta":
			if text.Len()+len(e.Delta) > 16000 {
				return message{}, errProvider
			}
			text.WriteString(e.Delta)
			publish(text.String())
		case "error", "response.failed", "response.incomplete":
			return message{}, errProvider
		case "response.completed":
			if e.Response.Status != "completed" {
				return message{}, errProvider
			}
			reply := message{Role: "assistant"}
			for _, item := range e.Response.Output {
				switch item.Type {
				case "reasoning":
					// Never display private reasoning.
				case "message":
					if item.Role != "assistant" || (item.Status != "" && item.Status != "completed") {
						return message{}, errProvider
					}
					for _, part := range item.Content {
						switch part.Type {
						case "output_text":
							reply.Content += part.Text
						case "refusal":
							reply.Content += part.Refusal
						default:
							return message{}, errProvider
						}
						if len(reply.Content) > 16000 {
							return message{}, errProvider
						}
					}
				case "function_call":
					if len(reply.ToolCalls) != 0 || (item.Namespace != "" && item.Namespace != "milo") || (item.Status != "" && item.Status != "completed") {
						return message{}, errProvider
					}
					reply.ToolCalls = append(reply.ToolCalls, toolCall{ID: item.CallID, Type: "function", Function: functionCall{Name: item.Name, Arguments: item.Arguments}})
				default:
					return message{}, errProvider
				}
			}
			return reply, nil
		}
	}
	if ctx.Err() != nil {
		return message{}, ctx.Err()
	}
	return message{}, errProvider
}

func (w *Workbench) completeSubscription(ctx context.Context, input completion, prompt string) (message, error) {
	if w.accounts == nil || !boundedText(input.Account, 256) || !boundedText(input.Model, 200) {
		return message{}, errConfig
	}
	token, err := w.accounts.access(ctx, input.Account)
	if err != nil {
		return message{}, err
	}
	body, err := json.Marshal(subscriptionPayload(input, prompt))
	if err != nil || len(body) > maxRequest*2 {
		return message{}, errInvalid
	}
	req, err := http.NewRequestWithContext(ctx, "POST", resource+"/responses", bytes.NewReader(body))
	if err != nil {
		return message{}, errProvider
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("User-Agent", "Milo")
	res, err := w.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return message{}, ctx.Err()
		}
		return message{}, errProvider
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return message{}, errProvider
	}
	return readSubscriptionStream(ctx, res.Body, func(text string) { w.publishStream(input.StreamID, text) })
}
