package oauth

import(
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestDesktopLoopback(t *testing.T){
	server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if r.ParseForm()!=nil||r.Form.Get("code")!="fixture-code"||r.Form.Get("client_secret")!="fixture-registration"{w.WriteHeader(400);return}
		_,_=w.Write([]byte(`{"access_token":"access","refresh_token":"refresh","token_type":"Bearer","expires_in":3600}`))
	}))
	defer server.Close()
	c:=Config{AuthorizationURL:server.URL+"/auth",TokenURL:server.URL+"/token",ClientID:"fixture",ClientSecret:"fixture-registration",Scopes:[]string{"mail"},OfflineConsent:true}
	token,configured,err:=AuthorizeDesktop(context.Background(),c,server.Client(),func(location string)error{
		u,err:=url.Parse(location);if err!=nil{return err}
		q:=u.Query()
		if q.Get("access_type")!="offline"||q.Get("prompt")!="consent"{t.Error("missing offline consent")}
		redirect:=q.Get("redirect_uri")
		for _,test:=range []struct{query string;status int}{{"state=wrong&code=x",400},{"state="+url.QueryEscape(q.Get("state"))+"&code=fixture-code",200}}{
			resp,err:=http.Get(redirect+"?"+test.query)
			if err!=nil{return err}
			resp.Body.Close()
			if resp.StatusCode!=test.status{t.Errorf("status %d",resp.StatusCode)}
		}
		return nil
	})
	if err!=nil||token.RefreshToken!="refresh"||configured.RedirectURI==""{t.Fatalf("loopback exchange: %v",err)}
	if _,err:=http.Get(configured.RedirectURI);err==nil{t.Fatal("listener survived completion")}
}
