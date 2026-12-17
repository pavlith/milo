package backend

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/pavlith/milo/sdk/go/oauth"
)

func TestOAuthAccountBindingAndCredentialIsolation(t *testing.T){
	ctx:=t.Context()
	dir:=t.TempDir()
	s,err:=Open(ctx,dir);if err!=nil{t.Fatal(err)}
	defer s.Close()
	vault:=&jobCredentials{values:make(map[string]string)}
	p,_:=mailProvider("google")
	secret:=mailOAuthSecret{Provider:p.id,Address:"reader@example.invalid",ClientID:"fixture-client",RedirectURI:"http://127.0.0.1:12345/oauth/callback",
		Token:oauth.Token{AccessToken:"fixture-access",RefreshToken:"fixture-refresh",ExpiresAt:time.Now().Add(time.Hour)}}
	id,err:=s.persistOAuthAccount(ctx,vault,p,secret,"")
	if err!=nil{t.Fatal(err)}
	entries,_,err:=s.listAccounts(ctx,"",true)
	if err!=nil||len(entries)!=1||entries[0].Provider!="google"{t.Fatalf("account registration: %v",err)}
	raw,_:=json.Marshal(entries)
	if strings.Contains(string(raw),"fixture-access")||strings.Contains(string(raw),"fixture-refresh"){t.Fatal("secret leaked to account projection")}
	c:=IMAPConfig{Host:p.imapHost,Port:993,Username:secret.Address}
	token,err:=s.imapSecret(ctx,vault,id,&c)
	if err!=nil||!c.OAuth2||string(token)!="fixture-access"{t.Fatal("OAuth credential resolution failed")}
	c.Host="other.example.invalid"
	if _,err:=s.imapSecret(ctx,vault,id,&c);!errors.Is(err,ErrOAuthProtected){t.Fatal("OAuth token permitted for arbitrary IMAP host")}
	c.Host=p.imapHost;c.Username="other@example.invalid"
	if _,err:=s.imapSecret(ctx,vault,id,&c);!errors.Is(err,ErrOAuthReconnect){t.Fatal("cross-mailbox token permitted")}
	smtp,key,err:=s.smtpSettings(ctx,id)
	if err!=nil{t.Fatal(err)}
	token,err=s.smtpSecret(ctx,vault,id,key,&smtp)
	if err!=nil||!smtp.OAuth2||string(token)!="fixture-access"{t.Fatal("SMTP OAuth credential resolution failed")}
	if _,err:=s.smtpSecret(ctx,vault,id,"unrelated-secret",&smtp);!errors.Is(err,ErrOAuthProtected){t.Fatal("wrong SMTP secret accepted")}
	if err:=s.requirePasswordAccount(ctx,id);!errors.Is(err,ErrOAuthProtected){t.Fatal("OAuth account editable as password account")}
	if _,err:=s.persistOAuthAccount(ctx,vault,p,secret,"");!errors.Is(err,ErrIMAPAccountExists)||len(vault.values)!=1{t.Fatal("duplicate account or orphaned secret")}
	secret.Token.AccessToken="fixture-next"
	reconnected,err:=s.persistOAuthAccount(ctx,vault,p,secret,id)
	if err!=nil||reconnected!=id||len(vault.values)!=1{t.Fatalf("reconnect: %v",err)}
	c.Username=secret.Address
	token,err=s.imapSecret(ctx,vault,id,&c)
	if err!=nil||string(token)!="fixture-next"{t.Fatal("old credential survived reconnect")}
	if err:=s.Close();err!=nil{t.Fatal(err)}
	s,err=Open(ctx,dir);if err!=nil{t.Fatal(err)}
	defer s.Close()
	token,err=s.imapSecret(ctx,vault,id,&c)
	if err!=nil||string(token)!="fixture-next"{t.Fatal("OAuth binding lost after reopen")}
}

func TestPasswordCredentialModeUnchanged(t *testing.T){
	ctx:=t.Context()
	s,err:=Open(ctx,t.TempDir());if err!=nil{t.Fatal(err)}
	defer s.Close()
	c:=IMAPConfig{Address:"user@example.invalid",Username:"user",Host:"mail.example.invalid",Port:993}
	id,err:=s.AddIMAPAccount(ctx,c);if err!=nil{t.Fatal(err)}
	vault:=&jobCredentials{values:map[string]string{id:"fixture-password"}}
	c.OAuth2=true
	raw,err:=s.imapSecret(ctx,vault,id,&c)
	if err!=nil||c.OAuth2||string(raw)!="fixture-password"{t.Fatal("password account mode changed")}
}
