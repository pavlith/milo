//go:build linux

package agent

import (
    "context"
    "crypto"
    "crypto/rand"
    "crypto/rsa"
    "crypto/sha256"
    "encoding/base64"
    "encoding/json"
    "errors"
    "io"
    "math/big"
    "net/http"
    "os"
    "strings"
    "testing"
    "time"

    "github.com/pavlith/milo/services/data/native"
)

func TestChatGPTIdentityChecksSignatureIssuerAudienceAndNonce(t *testing.T) {
    key, err := rsa.GenerateKey(rand.Reader, 2048)
    if err != nil { t.Fatal(err) }
    b64 := base64.RawURLEncoding.EncodeToString
    jwks := []jwk{{Kid:"test",Kty:"RSA",Alg:"RS256",Use:"sig",N:b64(key.N.Bytes()),E:b64(big.NewInt(int64(key.E)).Bytes())}}
    now := time.Now()
    claims := map[string]any{"iss":issuer,"sub":"subject","aud":[]string{"oaiapp_test"},"nonce":"nonce","email":"example@example.com","iat":now.Unix(),"exp":now.Add(time.Hour).Unix()}
    sign := func() string {
        body,_ := json.Marshal(claims)
        data := b64([]byte(`{"alg":"RS256","kid":"test"}`))+"."+b64(body)
        digest := sha256.Sum256([]byte(data))
        signature,err := rsa.SignPKCS1v15(rand.Reader,key,crypto.SHA256,digest[:])
        if err != nil { t.Fatal(err) }
        return data+"."+b64(signature)
    }
    token := sign()
    if id,err := verifyIdentity(token,"oaiapp_test","nonce",jwks,now);err!=nil || id.Subject!="subject" { t.Fatalf("valid identity refused: %v",err) }
    for _,test := range []struct{client,nonce string;keys []jwk}{{"oaiapp_other","nonce",jwks},{"oaiapp_test","wrong",jwks},{"oaiapp_test","nonce",nil}} {
        if _,err:=verifyIdentity(token,test.client,test.nonce,test.keys,now);err==nil {t.Fatal("invalid identity accepted")}
    }
    claims["iss"]="https://example.invalid"
    if _,err:=verifyIdentity(sign(),"oaiapp_test","nonce",jwks,now);err==nil {t.Fatal("wrong issuer accepted")}
    claims["iss"]=issuer;claims["exp"]=now.Add(-time.Hour).Unix()
    if _,err:=verifyIdentity(sign(),"oaiapp_test","nonce",jwks,now);err==nil {t.Fatal("expired identity accepted")}
}

type mockTransport func(*http.Request) (*http.Response,error)
func (f mockTransport) RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func jsonResponse(body string)*http.Response{return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(body)),Header:make(http.Header)}}

func TestChatGPTStoreRefreshAndRedaction(t *testing.T) {
	s := testAccounts(t)
	ctx := t.Context()
	f, err := s.load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	host := f.HostID
	initial := tokens{Access: "old-access", Refresh: "old-refresh", ID: "verified-id", Type: "Bearer", Scope: requestedScopes, Expires: 3600}
	f.Accounts = []account{{ClientID: "oaiapp_test", Subject: "subject", Email: "example@example.com", Tokens: initial, Expiry: time.Now().Add(-time.Minute)}}
	if err := s.save(ctx, f); err != nil {
		t.Fatal(err)
	}
	var key string
	if err := s.repo.QueryRowContext(ctx, "SELECT credential FROM accounts").Scan(&key); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(s.directory + "/" + key + ".secret")
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("credential permissions")
	}
	s.client = &http.Client{Transport: mockTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != issuer+"/api/accounts/oauth/token" || r.ParseForm() != nil ||
			r.Form.Get("refresh_token") != "old-refresh" || r.Form.Get("client_id") != "oaiapp_test" || r.Form.Get("resource") != resource {
			t.Error("wrong refresh request")
		}
		return jsonResponse(`{"access_token":"new-access","refresh_token":"new-refresh","token_type":"Bearer","expires_in":3600}`), nil
	})}
	token, err := s.access(context.Background(), "oaiapp_test")
	if err != nil || token != "new-access" {
		t.Fatalf("refresh failed: %v", err)
	}
	saved, err := s.load(ctx)
	if err != nil || saved.HostID != host || saved.Accounts[0].Tokens.Refresh != "new-refresh" || saved.Accounts[0].Tokens.ID != "verified-id" {
		t.Fatal("rotated credentials not saved")
	}
	w := &Workbench{accounts: s}
	raw, err := w.ChatGPTAccounts(context.Background())
	if err != nil || !strings.Contains(raw, "oaiapp_test") || strings.Contains(raw, "new-access") || strings.Contains(raw, "new-refresh") || strings.Contains(raw, "verified-id") {
		t.Fatal("account summary leaked credentials")
	}
	unlock, err := s.lock(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if second, err := s.lock(ctx); !errors.Is(err, context.DeadlineExceeded) {
		if second != nil {
			second()
		}
		t.Fatal("credential lock not enforced")
	}
}

func TestChatGPTPlanScopeRequired(t *testing.T){
    tkn:=tokens{Access:"access",Refresh:"refresh",Type:"Bearer",Expires:3600,Scope:"openid profile email offline_access resource.invoke"}
    if validTokens(tkn){t.Fatal("identity-only token accepted for inference")}
    tkn.Scope=requestedScopes
    if !validTokens(tkn){t.Fatal("valid token grant refused")}
}
func testAccounts(t *testing.T) *Accounts {
	t.Helper()
	var registry native.Registry
	s, err := NewAccounts(&registry, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Start(t.Context(), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { registry.Stop() })
	if err := os.MkdirAll(s.directory, 0700); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAccountImportIsOneTimeAndSecretsStayPrivate(t *testing.T) {
	s := testAccounts(t)
	ctx := t.Context()
	legacy := accountFile{HostID: "urn:uuid:12345678-1234-1234-1234-123456789abc", Accounts: []account{{ClientID: "example", Subject: "subject", Email: "a@example.com", Tokens: tokens{Access: "private-access", Refresh: "private-refresh"}, Expiry: time.Now()}}}
	raw, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.path(), raw, 0600); err != nil {
		t.Fatal(err)
	}
	loaded, err := s.load(ctx)
	if err != nil || len(loaded.Accounts) != 1 || loaded.Accounts[0].Tokens != legacy.Accounts[0].Tokens || loaded.HostID != legacy.HostID {
		t.Fatal("import failed", err)
	}
	var metadata string
	if err := s.repo.QueryRowContext(ctx, "SELECT client_id||subject||email||expiry||credential FROM accounts").Scan(&metadata); err != nil || strings.Contains(metadata, "private-") {
		t.Fatal("invalid metadata", err)
	}
	loaded.Accounts[0].Tokens = tokens{}
	if err := s.save(ctx, loaded); err != nil {
		t.Fatal(err)
	}
	loaded, err = s.load(ctx)
	if err != nil || loaded.Accounts[0].Tokens != (tokens{}) {
		t.Fatal("stale credentials imported again", err)
	}
}
