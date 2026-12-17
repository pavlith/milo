package oauth

import(
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestPKCEStateAndRefresh(t *testing.T){
	var challenge string
	server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if err:=r.ParseForm();err!=nil{t.Error(err);w.WriteHeader(400);return}
		switch r.Form.Get("grant_type"){
		case "authorization_code":
			sum:=sha256.Sum256([]byte(r.Form.Get("code_verifier")))
			if base64.RawURLEncoding.EncodeToString(sum[:])!=challenge||r.Form.Get("code")!="fixture-code"{t.Error("wrong PKCE exchange");w.WriteHeader(400);return}
		case "refresh_token":
			if r.Form.Get("refresh_token")!="refresh-fixture"{t.Error("wrong refresh");w.WriteHeader(400);return}
			_,_=w.Write([]byte(`{"access_token":"next","token_type":"Bearer","expires_in":3600}`));return
		default:w.WriteHeader(400);return
		}
		_,_=w.Write([]byte(`{"access_token":"initial","refresh_token":"refresh-fixture","token_type":"Bearer","expires_in":3600}`))
	}))
	defer server.Close()
	now:=time.Now()
	config:=Config{AuthorizationURL:server.URL+"/authorize",TokenURL:server.URL+"/token",ClientID:"test-client",RedirectURI:"http://127.0.0.1:12345/callback",Scopes:[]string{"mail.read"}}
	attempt,location,err:=Begin(config,now)
	if err!=nil{t.Fatal(err)}
	u,_:=url.Parse(location)
	challenge=u.Query().Get("code_challenge")
	state:=u.Query().Get("state")
	if challenge==""||state==""||u.Query().Get("code_challenge_method")!="S256"{t.Fatal("missing PKCE")}
	callback:=config.RedirectURI+"?code=fixture-code&state="+url.QueryEscape(state)
	if _,err:=attempt.Exchange(context.Background(),server.Client(),strings.Replace(callback,"/callback","/other",1),now);!errors.Is(err,ErrAttempt){t.Fatal("wrong callback accepted")}
	if _,err:=attempt.Exchange(context.Background(),server.Client(),config.RedirectURI+"?state=bad&code=x",now);!errors.Is(err,ErrAttempt){t.Fatal("wrong state accepted")}
	token,err:=attempt.Exchange(context.Background(),server.Client(),callback,now)
	if err!=nil||!token.Fresh(now)||token.RefreshToken!="refresh-fixture"{t.Fatalf("exchange failed: %v",err)}
	if _,err:=attempt.Exchange(context.Background(),server.Client(),callback,now);!errors.Is(err,ErrAttempt){t.Fatal("replayed callback accepted")}
	next,err:=Refresh(context.Background(),server.Client(),config,token,now)
	if err!=nil||next.AccessToken!="next"||next.RefreshToken!=token.RefreshToken{t.Fatalf("refresh failed: %v",err)}
}

func TestOAuthNoRedirectAndNoSecretInErrors(t *testing.T){
	hit:=false
	server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if r.URL.Path=="/target"{hit=true}
		w.Header().Set("Location","/target");w.WriteHeader(307)
	}))
	defer server.Close()
	c:=Config{AuthorizationURL:server.URL+"/auth",TokenURL:server.URL+"/token",ClientID:"fixture",RedirectURI:"http://127.0.0.1:12345/cb",Scopes:[]string{"test"}}
	_,err:=Refresh(context.Background(),server.Client(),c,Token{RefreshToken:"very-secret"},time.Now())
	if !errors.Is(err,ErrNetwork)||hit||strings.Contains(err.Error(),"very-secret"){t.Fatal("unsafe refresh redirect")}
	c.RedirectURI="http://example.invalid/cb"
	if _,_,err:=Begin(c,time.Now());!errors.Is(err,ErrConfiguration){t.Fatal("non-loopback HTTP redirect accepted")}
	if _,err:=XOAuth2("user\x01bad","token");!errors.Is(err,ErrToken){t.Fatal("SASL injection accepted")}
}

func TestRefreshRateLimit(t *testing.T) {
	server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.WriteHeader(http.StatusTooManyRequests)
		_,_=w.Write([]byte("private provider response"))
	}))
	defer server.Close()
	c:=Config{AuthorizationURL:server.URL+"/auth",TokenURL:server.URL+"/token",ClientID:"fixture",RedirectURI:"http://127.0.0.1:12345/cb",Scopes:[]string{"mail"}}
	_,err:=Refresh(context.Background(),server.Client(),c,Token{RefreshToken:"secret"},time.Now())
	if !errors.Is(err,ErrRateLimited)||strings.Contains(err.Error(),"private provider response"){t.Fatal("rate limit classification failed")}
}
