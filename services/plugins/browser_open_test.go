package plugins

import (
    "encoding/json"
    "testing"

    "github.com/pavlith/milo/sdk/go/protocol"
)

func TestExternalBrowserURL(t *testing.T) {
    for _, raw := range []string{"https://example.com", "http://127.0.0.1:8080/a", "https://example.com/docs?q=%20#top"} {
        if !validExternalURL(raw) { t.Fatalf("valid URL rejected: %q", raw) }
    }
    for _, raw := range []string{"javascript:alert(1)", "file:///tmp/x", "data:text/html,x", "https://user@example.com", "https://example.com:0", "https://example.com:65536", "https://example.com:", "https://example.com/%zz", "https://example.com\n", "https://example.com\\evil", "https://-example.com", "https://"} {
        if validExternalURL(raw) { t.Fatalf("invalid URL accepted: %q", raw) }
    }
}

func TestBrowserOpenGrant(t *testing.T) {
    source := testBundle()
    source.Manifest.Permissions = []string{browserOpenGrant}
    other := testBundle()
    other.Manifest.ID = "example.other"
    host, _ := testHost(t, func(dir string, services Services) *Host {
        h, err := newBundled(dir, services, nil, "android-arm64", []Bundle{source, other})
        if err != nil { t.Fatal(err) }
        return h
    })
    w := NewWorkbench(host)
    token := startPlugin(t, w, fixture)
    otherToken := startPlugin(t, w, other.Manifest.ID)
    params := `{"url":"https://example.com/docs"}`
    reply := w.Call(t.Context(), fixture, token, browserOpenGrant, params)
    if reply.Error != nil || reply.JSON != `"https://example.com/docs"` { t.Fatalf("authorization: %+v", reply) }
    reply = w.Call(t.Context(), other.Manifest.ID, otherToken, browserOpenGrant, params)
    if reply.Error == nil || reply.Error.Code != protocol.PermissionDenied { t.Fatalf("missing grant accepted: %+v", reply) }
    if _, failure := host.call(t.Context(), host.find(fixture, token), false, browserOpenGrant, json.RawMessage(params)); failure == nil || failure.Code != protocol.PermissionDenied {
        t.Fatal("backend browser launch authorized")
    }
    reply = w.Call(t.Context(), fixture, token, browserOpenGrant, `{"url":"file:///tmp/x"}`)
    if reply.Error == nil || reply.Error.Code != protocol.InvalidArguments { t.Fatalf("invalid URL authorized: %+v", reply) }
    w.Deactivate(fixture, token)
    if reply := w.Call(t.Context(), fixture, token, browserOpenGrant, params); reply.Error == nil { t.Fatal("expired activation authorized") }
}
