package plugins

import (
	"net/netip"
	"strings"
	"testing"
)

func TestLinkMetadataTargetPolicy(t *testing.T) {
	for _, raw := range []string{"https://example.com/a", "https://example.com:443/a?q=1"} {
		if !validMetadataURL(raw) { t.Fatalf("valid target rejected: %s", raw) }
	}
	for _, raw := range []string{"http://example.com", "https://example.com:8443", "https://127.0.0.1", "https://169.254.169.254", "https://localhost", "https://box.local", "https://user@example.com", "https://[::1]"} {
		if validMetadataURL(raw) { t.Fatalf("invalid target accepted: %s", raw) }
	}
	for _, raw := range []string{"0.0.0.0", "10.0.0.1", "100.100.100.200", "127.0.0.1", "169.254.169.254", "172.16.0.1", "192.168.1.1", "192.0.0.1", "192.0.2.1", "198.18.0.1", "198.51.100.1", "203.0.113.1", "224.1.1.1", "240.0.0.1", "::1", "::ffff:8.8.8.8", "2001:4860:4860::8888"} {
		if publicMetadataIP(netip.MustParseAddr(raw)) { t.Fatalf("non-public IPv4 accepted: %s", raw) }
	}
	if !publicMetadataIP(netip.MustParseAddr("8.8.8.8")) { t.Fatal("public IPv4 rejected") }
}

func TestLinkMetadataPlainHeadOnly(t *testing.T) {
	raw := `<!DOCTYPE html><html><head><title>Fallback &amp; title</title><meta name="description" content="First description"><meta property="og:title" content="Open Graph"><meta property="og:description" content="Text &amp; more"><meta property="og:site_name" content="Example site"></head><body><meta property="og:title" content="Ignored"></body></html>`
	got, err := readLinkMetadata(strings.NewReader(raw))
	if err != nil || got.Title != "Open Graph" || got.Description != "Text & more" || got.SiteName != "Example site" { t.Fatalf("metadata: %+v %v", got, err) }
	got, err = readLinkMetadata(strings.NewReader("<head><title>Title</title></head>"))
	if err != nil || got.Title != "Title" { t.Fatalf("fallback: %+v %v", got, err) }
	if _, err := readLinkMetadata(strings.NewReader("<head>" + strings.Repeat("x", maxMetadataHTML) + "</head>")); err == nil { t.Fatal("unbounded head accepted") }
	if got := boundedMetadataText(strings.Repeat("😀", 200), 256); got != strings.Repeat("😀", 128) { t.Fatal("UTF-16 limit mismatch") }
}

func TestLinkMetadataAuthorization(t *testing.T) {
	source := testBundle()
	source.Manifest.Permissions = []string{linkMetadataGrant}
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
	params := `{"url":"https://example.com"}`
	reply := w.Call(t.Context(), fixture, token, linkMetadataGrant, params)
	if reply.Error != nil || reply.JSON != `"https://example.com"` { t.Fatalf("authorization: %+v", reply) }
	for _, method := range []string{linkMetadataGrant, linkMetadataFetch} {
		if reply := w.Call(t.Context(), other.Manifest.ID, otherToken, method, params); reply.Error == nil { t.Fatal("missing grant accepted") }
		if _, failure := host.call(t.Context(), host.find(fixture, token), false, method, []byte(params)); failure == nil { t.Fatal("backend request authorized") }
		if reply := w.Call(t.Context(), fixture, token, method, `{"url":"https://127.0.0.1"}`); reply.Error == nil { t.Fatal("invalid destination accepted") }
	}
}
