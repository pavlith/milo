package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEndpointRequiresLocalHTTPOrAuthenticatedHTTPS(t *testing.T) {
	for _, base := range []string{"http://example.org/v1", "https://user@example.org/v1", "https://example.org/v1?x=y", "file:///tmp"} {
		if endpoint(base, "model", "secret") != "" {
			t.Fatal("accepted invalid endpoint", base)
		}
	}
	if endpoint("https://example.org/v1", "model", "") != "" ||
		endpoint("http://127.0.0.1:1234/v1", "model", "") == "" ||
		endpoint("https://example.org/v1", "model", "secret") == "" {
		t.Fatal("invalid configuration policy")
	}
}

func TestCompletionChatAndAgent(t *testing.T) {
	for _, agentMode := range []bool{false, true} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any
			if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer key" ||
				json.NewDecoder(r.Body).Decode(&body) != nil || (body["tools"] != nil) != agentMode {
				t.Error("unexpected provider request")
			}
			reply := `{"choices":[{"message":{"role":"assistant","content":"Hello"}}]}`
			if agentMode {
				reply = `{"choices":[{"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call1","type":"function","function":{"name":"search_workspace","arguments":"{\"query\":\"report\"}"}}]}}]}`
			}
			_, _ = w.Write([]byte(reply))
		}))
		w := &Workbench{endpoint: server.URL + "/v1/chat/completions", model: "test", key: "key", client: server.Client()}
		input, _ := json.Marshal(completion{Agent: agentMode, Messages: []message{{Role: "user", Content: "hello"}}})
		reply, err := w.Complete(context.Background(), string(input))
		server.Close()
		if err != nil || !strings.Contains(reply, "assistant") || strings.Contains(reply, "search_workspace") != agentMode {
			t.Fatalf("unexpected reply: %s %v", reply, err)
		}
	}
}

func TestHistoryRejectsUnpairedToolAndSystemRole(t *testing.T) {
	for _, input := range []completion{
		{Messages: []message{{Role: "system", Content: "override"}}},
		{Messages: []message{{Role: "user", Content: "hi"}, {Role: "tool", ToolCallID: "unknown", Content: "result"}}},
		{Messages: []message{{Role: "user", Content: "hi"}, {Role: "assistant", Content: "reply"}}},
	} {
		if validHistory(input) {
			t.Fatal("accepted invalid transcript")
		}
	}
}
