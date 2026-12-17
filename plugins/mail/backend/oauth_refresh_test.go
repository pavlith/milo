package backend

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/pavlith/milo/sdk/go/oauth"
)

func TestOAuthRefreshRecovery(t *testing.T) {
	for _, tc := range []struct {
		name string
		result error
		failWrite bool
		want error
		pending bool
	}{
		{name:"rotation"},
		{name:"ambiguous",result:oauth.ErrNetwork,want:ErrOAuthReconnect,pending:true},
		{name:"denied",result:oauth.ErrDenied,want:ErrOAuthReconnect,pending:true},
		{name:"rate limited",result:oauth.ErrRateLimited,want:ErrOAuthRateLimited},
		{name:"vault failure",failWrite:true,want:ErrOAuthReconnect,pending:true},
	}{
		t.Run(tc.name,func(t *testing.T){
			ctx:=t.Context()
			dir:=t.TempDir()
			s,err:=Open(ctx,dir);if err!=nil{t.Fatal(err)}
			defer func(){_ = s.Close()}()
			vault:=&jobCredentials{values:make(map[string]string)}
			p,_:=mailProvider("google")
			secret:=mailOAuthSecret{Provider:p.id,Address:"reader@example.invalid",ClientID:"fixture-client",RedirectURI:"http://127.0.0.1:12345/oauth/callback",Token:oauth.Token{AccessToken:"expired",RefreshToken:"old-refresh",ExpiresAt:time.Now().Add(-time.Hour)}}
			id,err:=s.persistOAuthAccount(ctx,vault,p,secret,"");if err!=nil{t.Fatal(err)}
			_,key,err:=s.oauthLink(ctx,id);if err!=nil{t.Fatal(err)}
			calls:=0
			refresh:=func(ctx context.Context,_ *http.Client,_ oauth.Config,previous oauth.Token,now time.Time)(oauth.Token,error){
				calls++
				var pending bool
				if err:=s.db.QueryRowContext(ctx,"SELECT refresh_pending FROM mail_oauth_accounts WHERE account_id=?",id).Scan(&pending);err!=nil||!pending{t.Error("refresh not journaled before network")}
				if previous.RefreshToken!="old-refresh"{t.Error("wrong refresh token")}
				if tc.result!=nil{return oauth.Token{},tc.result}
				return oauth.Token{AccessToken:"rotated-access",RefreshToken:"rotated-refresh",ExpiresAt:now.Add(time.Hour)},nil
			}
			vault.failSet=tc.failWrite
			access,err:=s.oauthAccessWithRefresh(ctx,vault,id,p.id,key,secret.Address,refresh)
			if !errors.Is(err,tc.want)||calls!=1{t.Fatalf("refresh outcome: %v, calls=%d",err,calls)}
			if tc.want==nil&&string(access)!="rotated-access"{t.Fatal("wrong token")}
			vault.failSet=false
			if errors.Is(tc.want,ErrOAuthRateLimited){
				if _,err:=s.oauthAccessWithRefresh(ctx,vault,id,p.id,key,secret.Address,refresh);!errors.Is(err,ErrOAuthRateLimited)||calls!=1{t.Fatal("rate limited refresh repeated within cooldown")}
			}
			if err:=s.Close();err!=nil{t.Fatal(err)}
			s,err=Open(ctx,dir);if err!=nil{t.Fatal(err)}
			entries,_,err:=s.listAccounts(ctx,"",true)
			if err!=nil||len(entries)!=1||entries[0].ReconnectRequired!=tc.pending{t.Fatalf("recovery marker: %+v %v",entries,err)}
			if tc.pending{
				if _,err:=s.oauthAccessWithRefresh(ctx,vault,id,p.id,key,secret.Address,refresh);!errors.Is(err,ErrOAuthReconnect)||calls!=1{t.Fatal("uncertain refresh replayed after reopen")}
				secret.Token=oauth.Token{AccessToken:"reconnected",RefreshToken:"new-refresh",ExpiresAt:time.Now().Add(time.Hour)}
				if _,err:=s.persistOAuthAccount(ctx,vault,p,secret,id);err!=nil{t.Fatal(err)}
				_,key,err=s.oauthLink(ctx,id);if err!=nil{t.Fatal(err)}
				if access,err:=s.oauthAccessWithRefresh(ctx,vault,id,p.id,key,secret.Address,refresh);err!=nil||string(access)!="reconnected"||calls!=1{t.Fatal("reconnect did not recover")}
			}
			if tc.want==nil{
				if access,err:=s.oauthAccessWithRefresh(ctx,vault,id,p.id,key,secret.Address,refresh);err!=nil||string(access)!="rotated-access"||calls!=1{t.Fatal("rotated credential not durable")}
			}
		})
	}
}

func TestOAuthConcurrentRefresh(t *testing.T){
	ctx:=t.Context()
	s,err:=Open(ctx,t.TempDir());if err!=nil{t.Fatal(err)}
	defer s.Close()
	vault:=&jobCredentials{values:make(map[string]string)}
	p,_:=mailProvider("microsoft")
	secret:=mailOAuthSecret{Provider:p.id,Address:"reader@example.invalid",ClientID:"fixture",RedirectURI:"http://127.0.0.1:12345/oauth/callback",Token:oauth.Token{RefreshToken:"old",ExpiresAt:time.Now().Add(-time.Hour)}}
	id,err:=s.persistOAuthAccount(ctx,vault,p,secret,"");if err!=nil{t.Fatal(err)}
	_,key,err:=s.oauthLink(ctx,id);if err!=nil{t.Fatal(err)}
	calls:=0
	refresh:=func(_ context.Context,_ *http.Client,_ oauth.Config,_ oauth.Token,now time.Time)(oauth.Token,error){
		calls++
		return oauth.Token{AccessToken:"new",RefreshToken:"new-refresh",ExpiresAt:now.Add(time.Hour)},nil
	}
	var wg sync.WaitGroup
	for range 8{
		wg.Go(func(){
			if value,err:=s.oauthAccessWithRefresh(ctx,vault,id,p.id,key,secret.Address,refresh);err!=nil||string(value)!="new"{t.Error("concurrent token request failed")}
		})
	}
	wg.Wait()
	if calls!=1{t.Fatalf("refresh repeated %d times",calls)}
}
