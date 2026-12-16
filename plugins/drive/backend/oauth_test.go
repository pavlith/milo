package backend

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type testOAuthKeyring struct {
	value []byte
	writes int
}

func (k *testOAuthKeyring) Get(context.Context, string) ([]byte, error) {
	return k.value, nil
}
func (k *testOAuthKeyring) Set(_ context.Context, _ string, value []byte) error {
	k.value = append([]byte(nil), value...)
	k.writes++
	return nil
}
func (k *testOAuthKeyring) Delete(context.Context, string) error {
	k.value = nil
	return nil
}

type oauthTestTransport func(*http.Request) (*http.Response, error)

func (f oauthTestTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestOAuthRefreshRotatesKeyringToken(t *testing.T) {
	token := oauthToken{Access: "old-access", Refresh: "old-refresh", ClientID: "test-client-id", ClientSecret: "test-secret",
		Account: "account", Expires: time.Now().Add(-time.Minute)}
	raw, err := json.Marshal(token)
	must(t, err)
	keyring := &testOAuthKeyring{value: raw}
	calls := 0
	d := &desktopDrive{credentials: keyring, http: &http.Client{Transport: oauthTestTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.Method != http.MethodPost || req.URL.String() != oauthHost+"/token" {
			t.Fatalf("unexpected OAuth endpoint: %s %s", req.Method, req.URL)
		}
		must(t, req.ParseForm())
		if req.Form.Get("grant_type") != "refresh_token" || req.Form.Get("refresh_token") != token.Refresh ||
			req.Form.Get("client_id") != token.ClientID || req.Form.Get("client_secret") != token.ClientSecret {
			t.Fatal("incorrect refresh form")
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader(`{"access_token":"new-access","refresh_token":"new-refresh","expires_in":3600}`))}, nil
	})}}
	first, err := d.cloud(t.Context())
	must(t, err)
	second, err := d.cloud(t.Context())
	must(t, err)
	if first.token.Access != "new-access" || second.token.Refresh != "new-refresh" ||
		second.token.Account != token.Account || calls != 1 || keyring.writes != 1 {
		t.Fatal("token rotation was not persisted or was repeated")
	}
}

func TestOAuthExpiredLegacyTokenRequiresAuthorization(t *testing.T) {
	raw, err := json.Marshal(oauthToken{Access: "legacy", Account: "account", Expires: time.Now().Add(-time.Hour)})
	must(t, err)
	d := &desktopDrive{credentials: &testOAuthKeyring{value: raw}}
	if _, err := d.cloud(t.Context()); !errors.Is(err, errAuth) {
		t.Fatalf("expected authorization error, got %v", err)
	}
}
