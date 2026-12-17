// Package oauth implements provider-neutral OAuth 2.0 public-client
// primitives. It owns neither a browser nor a credential store. Callers must
// supply a trusted provider configuration and persist tokens in their
// authorized secret store, never in ordinary resource metadata.
package oauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"
)

var (
	ErrConfiguration=errors.New("invalid OAuth client configuration")
	ErrAttempt=errors.New("OAuth authorization attempt invalid or expired")
	ErrDenied=errors.New("OAuth authorization denied or expired")
	ErrNetwork=errors.New("OAuth token endpoint unavailable")
	ErrRateLimited=errors.New("OAuth token endpoint rate limited")
	ErrToken=errors.New("invalid OAuth token response")
)

type Config struct {
	AuthorizationURL string
	TokenURL string
	ClientID string
	ClientSecret string // optional installed-app registration value
	OfflineConsent bool // Google desktop offline authorization
	RedirectURI string
	Scopes []string
}

type Token struct {
	AccessToken string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	ExpiresAt time.Time `json:"expires_at"`
	Scope string `json:"scope,omitempty"`
}

func(t Token) Fresh(now time.Time)bool{
	return validSecret(t.AccessToken)&&t.ExpiresAt.After(now.Add(time.Minute))
}

func validSecret(s string)bool{
	return s!=""&&len(s)<=16384&&!strings.ContainsFunc(s,func(r rune)bool{return unicode.IsControl(r)||unicode.IsSpace(r)})
}

func endpoint(value string)(*url.URL,error){
	u,err:=url.Parse(value)
	if err!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.Fragment!=""||u.RawQuery!=""||u.Opaque!=""{
		return nil,ErrConfiguration
	}
	return u,nil
}

func redirect(value string)(*url.URL,error){
	u,err:=url.Parse(value)
	if err!=nil||u.User!=nil||u.Fragment!=""||u.RawQuery!=""||u.Opaque!=""||u.Path==""{return nil,ErrConfiguration}
	// Desktop public clients use an actual loopback listener. A platform
	// callback handler must verify the exact redirect path and state.
	if u.Scheme=="http"{
		ip:=net.ParseIP(u.Hostname())
		if ip==nil||!ip.IsLoopback()||u.Port()==""{return nil,ErrConfiguration}
	}else if u.Scheme!="https"||u.Hostname()==""{return nil,ErrConfiguration}
	return u,nil
}

func(c Config) validate()error{
	if _,err:=endpoint(c.AuthorizationURL);err!=nil{return err}
	if _,err:=endpoint(c.TokenURL);err!=nil{return err}
	if _,err:=redirect(c.RedirectURI);err!=nil{return err}
	if !validSecret(c.ClientID)||len(c.ClientID)>512||len(c.Scopes)==0||len(c.Scopes)>16{return ErrConfiguration}
	if c.ClientSecret!=""&&!validSecret(c.ClientSecret){return ErrConfiguration}
	for _,s:=range c.Scopes{if !validSecret(s)||len(s)>512{return ErrConfiguration}}
	return nil
}

type Attempt struct {
	mu sync.Mutex
	config Config
	state,verifier string
	expires time.Time
	used bool
}

func randomValue()(string,error){
	var raw [32]byte
	if _,err:=rand.Read(raw[:]);err!=nil{return "",ErrAttempt}
	return base64.RawURLEncoding.EncodeToString(raw[:]),nil
}

// Begin creates one short-lived, single-use state and S256 verifier.
func Begin(c Config,now time.Time)(*Attempt,string,error){
	if err:=c.validate();err!=nil{return nil,"",err}
	state,err:=randomValue();if err!=nil{return nil,"",err}
	verifier,err:=randomValue();if err!=nil{return nil,"",err}
	c.Scopes=append([]string(nil),c.Scopes...)
	sum:=sha256.Sum256([]byte(verifier))
	u,_:=endpoint(c.AuthorizationURL)
	u.RawQuery=url.Values{
		"client_id":{c.ClientID},"redirect_uri":{c.RedirectURI},
		"response_type":{"code"},"scope":{strings.Join(c.Scopes," ")},
		"state":{state},"code_challenge":{base64.RawURLEncoding.EncodeToString(sum[:])},
		"code_challenge_method":{"S256"},
	}.Encode()
	if c.OfflineConsent {
		q:=u.Query()
		q.Set("access_type","offline")
		q.Set("prompt","consent")
		u.RawQuery=q.Encode()
	}
	return &Attempt{config:c,state:state,verifier:verifier,expires:now.Add(10*time.Minute)},u.String(),nil
}

// Exchange accepts only the callback matching the exact configured redirect,
// with one state and code. Neither malformed callbacks nor endpoint errors
// expose codes, tokens or server response bodies.
func(a *Attempt) Exchange(ctx context.Context,client *http.Client,callback string,now time.Time)(Token,error){
	a.mu.Lock()
	if a.used||!now.Before(a.expires){a.mu.Unlock();return Token{},ErrAttempt}
	u,err:=url.Parse(callback)
	target,_:=redirect(a.config.RedirectURI)
	if err!=nil||u.Scheme!=target.Scheme||u.Host!=target.Host||u.Path!=target.Path||u.RawPath!=target.RawPath||
		u.User!=nil||u.Fragment!=""||u.Opaque!=""{a.mu.Unlock();return Token{},ErrAttempt}
	q,err:=url.ParseQuery(u.RawQuery)
	if err!=nil||len(q["state"])!=1||subtle.ConstantTimeCompare([]byte(q.Get("state")),[]byte(a.state))!=1{
		a.mu.Unlock();return Token{},ErrAttempt
	}
	a.used=true
	verifier:=a.verifier
	a.verifier,a.state="",""
	config:=a.config
	a.mu.Unlock()
	if q.Has("error"){return Token{},ErrDenied}
	if len(q["code"])!=1||!validSecret(q.Get("code")){return Token{},ErrAttempt}
	return exchange(ctx,client,config,url.Values{
		"grant_type":{"authorization_code"},"client_id":{config.ClientID},
		"redirect_uri":{config.RedirectURI},"code":{q.Get("code")},"code_verifier":{verifier},
	},now)
}

// Refresh preserves the old refresh token when the provider does not rotate
// it. Callers serialize refresh per credential and persist the result before
// releasing the lock. Never automatically replay an ambiguous refresh.
func Refresh(ctx context.Context,client *http.Client,c Config,previous Token,now time.Time)(Token,error){
	if err:=c.validate();err!=nil{return Token{},err}
	if !validSecret(previous.RefreshToken){return Token{},ErrDenied}
	next,err:=exchange(ctx,client,c,url.Values{"grant_type":{"refresh_token"},"client_id":{c.ClientID},"refresh_token":{previous.RefreshToken}},now)
	if err!=nil{return Token{},err}
	if next.RefreshToken==""{next.RefreshToken=previous.RefreshToken}
	if next.Scope==""{next.Scope=previous.Scope}
	return next,nil
}

func exchange(ctx context.Context,client *http.Client,c Config,form url.Values,now time.Time)(Token,error){
	if c.ClientSecret!=""{form.Set("client_secret",c.ClientSecret)}
	if client==nil{client=http.DefaultClient}
	safe:=*client
	safe.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
	ctx,cancel:=context.WithTimeout(ctx,10*time.Second)
	defer cancel()
	req,err:=http.NewRequestWithContext(ctx,http.MethodPost,c.TokenURL,strings.NewReader(form.Encode()))
	if err!=nil{return Token{},ErrConfiguration}
	req.Header.Set("Content-Type","application/x-www-form-urlencoded")
	req.Header.Set("Accept","application/json")
	resp,err:=safe.Do(req)
	if err!=nil{return Token{},ErrNetwork}
	defer resp.Body.Close()
	if resp.StatusCode==http.StatusTooManyRequests{return Token{},ErrRateLimited}
	if resp.StatusCode==400||resp.StatusCode==401||resp.StatusCode==403{return Token{},ErrDenied}
	if resp.StatusCode!=200{return Token{},ErrNetwork}
	const limit=64<<10
	raw,err:=io.ReadAll(io.LimitReader(resp.Body,limit+1))
	if err!=nil||len(raw)>limit{return Token{},ErrToken}
	var reply struct{
		Access string `json:"access_token"`
		Refresh string `json:"refresh_token"`
		Type string `json:"token_type"`
		Expires int64 `json:"expires_in"`
		Scope string `json:"scope"`
	}
	if json.Unmarshal(raw,&reply)!=nil||!strings.EqualFold(reply.Type,"Bearer")||!validSecret(reply.Access)||
		(reply.Refresh!=""&&!validSecret(reply.Refresh))||reply.Expires<=0||reply.Expires>86400*30||len(reply.Scope)>8192{
		return Token{},ErrToken
	}
	return Token{AccessToken:reply.Access,RefreshToken:reply.Refresh,ExpiresAt:now.Add(time.Duration(reply.Expires)*time.Second),Scope:reply.Scope},nil
}

// XOAuth2 constructs the SASL initial response. Only verified TLS transport
// callers may send the result. The response is sensitive and must not be logged.
func XOAuth2(user,token string)([]byte,error){
	if !validSecret(user)||len(user)>254||!validSecret(token){return nil,ErrToken}
	return []byte("user="+user+"\x01auth=Bearer "+token+"\x01\x01"),nil
}
