package oauth

import (
	"context"
	"crypto/subtle"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const callbackPath="/oauth/callback"

// AuthorizeDesktop owns an ephemeral IPv4 loopback listener and one
// authorization attempt. open must launch the system browser, not a WebView.
// The listener is closed on success, error or cancellation.
func AuthorizeDesktop(ctx context.Context,c Config,client *http.Client,open func(string)error)(Token,Config,error){
	if open==nil{return Token{},c,ErrConfiguration}
	listener,err:=net.Listen("tcp4","127.0.0.1:0")
	if err!=nil{return Token{},c,ErrNetwork}
	defer listener.Close()
	c.RedirectURI="http://"+listener.Addr().String()+callbackPath
	attempt,location,err:=Begin(c,time.Now())
	if err!=nil{return Token{},c,err}
	ctx,cancel:=context.WithTimeout(ctx,10*time.Minute)
	defer cancel()
	target,_:=url.Parse(c.RedirectURI)
	callbacks:=make(chan string,1)
	done:=make(chan struct{})
	server:=&http.Server{
		ReadHeaderTimeout:5*time.Second,ReadTimeout:5*time.Second,WriteTimeout:5*time.Second,
		IdleTimeout:5*time.Second,MaxHeaderBytes:8192,
		Handler:http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
			w.Header().Set("Cache-Control","no-store")
			w.Header().Set("Referrer-Policy","no-referrer")
			w.Header().Set("Content-Security-Policy","default-src 'none'; frame-ancestors 'none'")
			w.Header().Set("Content-Type","text/plain; charset=utf-8")
			if r.Method!="GET"||r.Host!=target.Host||r.URL.Path!=callbackPath||r.URL.RawPath!=""||len(r.URL.RawQuery)>8192{
				w.WriteHeader(http.StatusBadRequest);return
			}
			q,err:=url.ParseQuery(r.URL.RawQuery)
			attempt.mu.Lock()
			valid:=err==nil&&!attempt.used&&len(q["state"])==1&&subtle.ConstantTimeCompare([]byte(q.Get("state")),[]byte(attempt.state))==1
			attempt.mu.Unlock()
			if !valid||(!q.Has("error")&&(len(q["code"])!=1||!validSecret(q.Get("code")))){
				w.WriteHeader(http.StatusBadRequest);return
			}
			// A browser may retry the callback. Only one result is consumed.
			select{
			case callbacks<-c.RedirectURI+"?"+r.URL.RawQuery:
				_,_=w.Write([]byte("Return to Milo to finish connecting your account."))
			default:w.WriteHeader(http.StatusConflict)
			}
		}),
	}
	go func(){defer close(done);_ = server.Serve(listener)}()
	defer func(){_ = server.Close();<-done}()
	if err:=open(location);err!=nil{return Token{},c,ErrNetwork}
	select{
	case <-ctx.Done():return Token{},c,ctx.Err()
	case <-done:return Token{},c,ErrNetwork
	case callback:=<-callbacks:
		if !strings.HasPrefix(callback,c.RedirectURI+"?"){return Token{},c,ErrAttempt}
		token,err:=attempt.Exchange(ctx,client,callback,time.Now())
		return token,c,err
	}
}
