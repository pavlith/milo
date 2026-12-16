package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

const testStreamID = "0123456789abcdef0123456789abcdef"

func event(data string) string { return "data: " + data + "\n\n" }

func TestReadStreamAssemblesTextAndToolFragments(t *testing.T) {
	body := ": heartbeat\r\n\r\n" +
		event(`{"choices":[{"index":0,"delta":{"role":"assistant","content":"Let "}}]}`) +
		"data: {\"choices\":[{\"index\":0,\n" +
		"data: \"delta\":{\"content\":\"me search.\"}}]}\n\n" +
		event(`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call1","type":"function","function":{"name":"search_workspace","arguments":"{\"query\":"}}]}}]}`) +
		event(`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"report\"}"}}]}}]}`) +
		event(`{"choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`) +
		event(`{"choices":[],"usage":{"total_tokens":20}}`) + event("[DONE]")
	var snapshots []string
	reply, err := readStream(context.Background(), strings.NewReader(body), func(text string) {
		snapshots = append(snapshots, text)
	})
	if err != nil || reply.Content != "Let me search." ||
		!reflect.DeepEqual(snapshots, []string{"Let ", "Let me search."}) ||
		len(reply.ToolCalls) != 1 || reply.ToolCalls[0].ID != "call1" ||
		reply.ToolCalls[0].Function.Arguments != `{"query":"report"}` ||
		!allowedReply(completion{Mode: "ask"}, reply.ToolCalls[0]) {
		t.Fatalf("unexpected stream result: %#v snapshots=%v error=%v", reply, snapshots, err)
	}
}

func TestReadStreamRejectsIncompleteAndInvalidResponses(t *testing.T) {
	tool := event(`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call1","type":"function","function":{"name":"search_workspace","arguments":"{\"query\":\"report\"}"}}]}}]}`)
	finish := event(`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`)
	for name, body := range map[string]string{
		"disconnect": tool + finish,
		"missing finish": tool + event("[DONE]"),
		"bad JSON": event("{broken") + event("[DONE]"),
		"second tool": event(`{"choices":[{"delta":{"tool_calls":[{"index":1}]}}]}`) + event("[DONE]"),
		"provider error": event(`{"error":{"message":"failed"}}`) + event("[DONE]"),
		"truncated": event(`{"choices":[{"delta":{"content":"hi"},"finish_reason":"length"}]}`) + event("[DONE]"),
		"wrong role": event(`{"choices":[{"delta":{"role":"user","content":"hi"},"finish_reason":"stop"}]}`) + event("[DONE]"),
		"oversized": event(`{"choices":[{"delta":{"content":"` + strings.Repeat("x", 16001) + `"},"finish_reason":"stop"}]}`) + event("[DONE]"),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := readStream(context.Background(), strings.NewReader(body), func(string) {}); err == nil {
				t.Fatal("accepted invalid stream")
			}
		})
	}
}

func TestCompleteStreamsSnapshotsAndCleansUp(t *testing.T) {
	for _, cancel := range []bool{false, true} {
		t.Run(fmt.Sprint("cancel=", cancel), func(t *testing.T) {
			release := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var payload map[string]any
				if json.NewDecoder(r.Body).Decode(&payload) != nil || payload["stream"] != true {
					t.Error("stream not requested")
				}
				w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
				fmt.Fprint(w, event(`{"choices":[{"delta":{"role":"assistant","content":"First"}}]}`))
				w.(http.Flusher).Flush()
				select {
				case <-release:
					fmt.Fprint(w, event(`{"choices":[{"delta":{"content":" second"},"finish_reason":"stop"}]}`)+event("[DONE]"))
				case <-r.Context().Done():
				}
			}))
			defer server.Close()
			ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
			defer stop()
			w := &Workbench{endpoint: server.URL, model: "test", client: server.Client()}
			input, _ := json.Marshal(completion{Mode: "ask", StreamID: testStreamID, Messages: []message{{Role: "user", Content: "hi"}}})
			type outcome struct { reply string; err error }
			done := make(chan outcome, 1)
			go func() {
				reply, err := w.Complete(ctx, string(input))
				done <- outcome{reply, err}
			}()
			deadline := time.Now().Add(3*time.Second)
			for w.PollStream(testStreamID) != "First" && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
			}
			if w.PollStream(testStreamID) != "First" {
				t.Error("first chunk not visible before completion")
			}
			if w.PollStream("ffffffffffffffffffffffffffffffff") != "" {
				t.Error("snapshot leaked across stream IDs")
			}
			if cancel {
				stop()
			} else {
				close(release)
			}
			result := <-done
			if cancel {
				if !errors.Is(result.err, context.Canceled) || result.reply != "" {
					t.Fatalf("cancelled stream returned %#v", result)
				}
			} else if result.err != nil || !strings.Contains(result.reply, "First second") {
				t.Fatalf("unexpected final result %#v", result)
			}
			if w.PollStream(testStreamID) != "" {
				t.Fatal("stream snapshot retained after completion")
			}
		})
	}
}

func TestCompleteStreamRejectsOutOfModeTool(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, event(`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call1","type":"function","function":{"name":"run_action","arguments":"{\"id\":\"test.create\",\"args\":{}}"}}]},"finish_reason":"tool_calls"}]}`)+event("[DONE]"))
	}))
	defer server.Close()
	w := &Workbench{endpoint: server.URL, model: "test", client: server.Client()}
	input, _ := json.Marshal(completion{Mode: "ask", StreamID: testStreamID, Messages: []message{{Role: "user", Content: "hi"}}})
	if reply, err := w.Complete(context.Background(), string(input)); err == nil || reply != "" {
		t.Fatalf("accepted forbidden streamed action: %s %v", reply, err)
	}
}

func TestStreamJSONCompatibilityAndLimit(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		t.Run(fmt.Sprint("disabled=", disabled), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var payload map[string]any
				if json.NewDecoder(r.Body).Decode(&payload) != nil || (payload["stream"] == true) == disabled {
					t.Error("wrong stream setting")
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"Hello"}}]}`)
			}))
			defer server.Close()
			w := &Workbench{endpoint: server.URL, model: "test", client: server.Client(), streamDisabled: disabled}
			input, _ := json.Marshal(completion{Mode: "ask", StreamID: testStreamID, Messages: []message{{Role: "user", Content: "hi"}}})
			if reply, err := w.Complete(context.Background(), string(input)); err != nil || !strings.Contains(reply, "Hello") {
				t.Fatalf("JSON completion failed: %s %v", reply, err)
			}
		})
	}
	var w Workbench
	for i := 0; i < maxStreams; i++ {
		if !w.beginStream(fmt.Sprintf("%032x", i)) {
			t.Fatal("valid slot refused")
		}
	}
	if w.beginStream(testStreamID) || w.beginStream(fmt.Sprintf("%032x", 0)) {
		t.Fatal("stream limit or duplicate ID not enforced")
	}
	w.endStream(fmt.Sprintf("%032x", 0))
	if !w.beginStream(testStreamID) || validStreamID("not-an-id") {
		t.Fatal("stream slot not released or invalid ID accepted")
	}
}
