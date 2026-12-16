package audio

import (
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const openAIBase = "https://api.openai.com/v1"

type capability uint8

const (
	stt capability = 1 << iota
	tts
	realtime
)

type ProviderSpec struct {
	ID                 string
	STT, TTS, Realtime bool
	base               string
}

type providerRegistry []ProviderSpec

var registry = providerRegistry{
	{ID: "openai", STT: true, TTS: true, Realtime: true, base: openAIBase},
	{ID: "compatible", STT: true, TTS: true},
	{ID: "whisper", STT: true},
	{ID: "espeak", TTS: true},
	{ID: "offline", Realtime: true},
}

func (r providerRegistry) find(id string) ProviderSpec {
	for _, provider := range r {
		if provider.ID == id {
			return provider
		}
	}
	return ProviderSpec{}
}

func (r providerRegistry) supports(id string, capability capability) bool {
	p := r.find(id)
	return id == "none" || (capability == stt && p.STT) ||
		(capability == tts && p.TTS) || (capability == realtime && p.Realtime)
}

func validateEndpoint(raw string) (base string, local, ok bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || len(raw) > 1024 || u.Hostname() == "" || u.User != nil ||
		u.ForceQuery || u.RawQuery != "" || strings.Contains(raw, "#") || u.Opaque != "" {
		return "", false, false
	}
	host := u.Hostname()
	if ip := net.ParseIP(host); ip != nil {
		local = ip.IsLoopback()
	}
	if strings.EqualFold(host, "localhost") {
		local = true
		port := u.Port()
		u.Host = "127.0.0.1"
		if port != "" {
			u.Host = net.JoinHostPort("127.0.0.1", port)
		}
	}
	if u.Scheme != "https" && !(local && u.Scheme == "http") {
		return "", false, false
	}
	return strings.TrimRight(u.String(), "/"), local, true
}

func transportClient(local bool) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if local {
		transport.Proxy = nil
	}
	return &http.Client{Transport: transport, Timeout: 90 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
