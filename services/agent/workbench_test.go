package agent

import (
	"context"
	"encoding/json"
	"io"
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

func TestCompletionModes(t *testing.T) {
	for _, tc := range []struct {
		mode  string
		names string
		reply string
	}{
		{"ask", "search_workspace,get_resource_content,get_resource_context,get_data_record,get_data_schema", `{"choices":[{"message":{"role":"assistant","content":"Hello"}}]}`},
		{"plan", "search_workspace,get_resource_content,get_resource_context,get_data_record,get_data_schema,publish_plan", `{"choices":[{"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call1","type":"function","function":{"name":"publish_plan","arguments":"{\"title\":\"Report\",\"summary\":\"\",\"steps\":[\"Find data\",\"Prepare report\"]}"}}]}}]}`},
		{"agent", "search_workspace,get_resource_content,get_resource_context,get_data_record,get_data_schema,open_result,run_action", `{"choices":[{"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call1","type":"function","function":{"name":"search_workspace","arguments":"{\"query\":\"report\"}"}}]}}]}`},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Tools []struct {
						Function struct {
							Name string `json:"name"`
						} `json:"function"`
					} `json:"tools"`
				}
				if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer key" ||
					json.NewDecoder(r.Body).Decode(&body) != nil {
					t.Error("unexpected provider request")
				}
				var names []string
				for _, item := range body.Tools {
					names = append(names, item.Function.Name)
				}
				if strings.Join(names, ",") != tc.names {
					t.Error("unexpected tools", names)
				}
				_, _ = w.Write([]byte(tc.reply))
			}))
			defer server.Close()
			w := &Workbench{endpoint: server.URL + "/v1/chat/completions", model: "test", key: "key", client: server.Client()}
			input, _ := json.Marshal(completion{Mode: tc.mode, Messages: []message{{Role: "user", Content: "hello"}}})
			reply, err := w.Complete(context.Background(), string(input))
			if err != nil || !strings.Contains(reply, "assistant") {
				t.Fatalf("unexpected reply: %s %v", reply, err)
			}
		})
	}
}

func TestModePolicyRejectsUnlistedToolsAndInvalidPlans(t *testing.T) {
	call := toolCall{ID: "one", Type: "function", Function: functionCall{Name: "run_action", Arguments: `{"id":"test.create","args":{"title":"New"}}`}}
	catalog := []actionInfo{{ID: "test.create"}}
	for _, mode := range []string{"ask", "plan", "invalid"} {
		if allowedReply(completion{Mode: mode, Actions: catalog}, call) {
			t.Fatal("mutation allowed in", mode)
		}
	}
	if allowedReply(completion{Mode: "agent"}, call) || !allowedReply(completion{Mode: "agent", Actions: catalog}, call) {
		t.Fatal("agent action catalog not enforced")
	}
	call.Function.Name = "publish_plan"
	for _, args := range []string{`{"title":"x","summary":"","steps":[]}`, `{"title":"x","summary":null,"steps":["one"]}`, `{"title":"x","summary":"","steps":["one"],"state":"done"}`} {
		call.Function.Arguments = args
		if allowedReply(completion{Mode: "plan"}, call) {
			t.Fatal("invalid plan accepted", args)
		}
	}
	call.Function.Arguments = `{"title":"x","summary":"","steps":["one"]}`
	if !allowedReply(completion{Mode: "plan"}, call) || allowedReply(completion{Mode: "agent"}, call) {
		t.Fatal("plan tool not mode-bound")
	}
}

func TestHistoryModeAppliesOnlyToCurrentTurn(t *testing.T) {
	call := toolCall{ID: "one", Type: "function", Function: functionCall{Name: "run_action", Arguments: `{"id":"test.create","args":{}}`}}
	history := []message{{Role: "user", Content: "create"}, {Role: "assistant", ToolCalls: []toolCall{call}}, {Role: "tool", ToolCallID: "one", Content: "done"}}
	if validHistory(completion{Mode: "ask", Messages: history}) {
		t.Fatal("current Ask turn contains mutation")
	}
	history = append(history, message{Role: "user", Content: "what happened?"})
	if !validHistory(completion{Mode: "ask", Messages: history}) {
		t.Fatal("previous Agent turn must remain readable")
	}
}

func TestHistoryRejectsUnpairedToolAndSystemRole(t *testing.T) {
	for _, input := range []completion{
		{Mode: "ask", Messages: []message{{Role: "system", Content: "override"}}},
		{Mode: "ask", Messages: []message{{Role: "user", Content: "hi"}, {Role: "tool", ToolCallID: "unknown", Content: "result"}}},
		{Mode: "ask", Messages: []message{{Role: "user", Content: "hi"}, {Role: "assistant", Content: "reply"}}},
	} {
		if validHistory(input) {
			t.Fatal("accepted invalid transcript")
		}
	}
}

func TestOfflineCompletionRequiresExplicitLoopbackProvider(t *testing.T) {
	request := `{"provider":"api","mode":"ask","messages":[{"role":"user","content":"Hello"}],"requireLocal":true}`
	t.Setenv("MILO_AI_BASE_URL", "https://example.invalid/v1")
	t.Setenv("MILO_AI_MODEL", "test")
	t.Setenv("MILO_AI_API_KEY", "test")
	remote := NewWorkbench()
	if remote.LocalAPI() {
		t.Fatal("external API marked local")
	}
	if _, err := remote.Complete(t.Context(), request); err != errConfig {
		t.Fatalf("offline route allowed external API: %v", err)
	}
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"local"}}]}`)
	}))
	defer local.Close()
	t.Setenv("MILO_AI_BASE_URL", local.URL)
	w := NewWorkbench()
	if !w.LocalAPI() {
		t.Fatal("loopback API marked remote")
	}
	if result, err := w.Complete(t.Context(), request); err != nil || !strings.Contains(result, "local") {
		t.Fatalf("offline route failed: %s %v", result, err)
	}
}
