package backend

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"net/http"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/oauth"
)

const oauthAccountMigration = `CREATE TABLE mail_oauth_accounts(
	account_id TEXT PRIMARY KEY REFERENCES imap_accounts(account_id) ON DELETE CASCADE,
	provider TEXT NOT NULL CHECK(provider IN ('google','microsoft')),
	secret_id TEXT NOT NULL UNIQUE
);`

const oauthRefreshMigration = `ALTER TABLE mail_oauth_accounts ADD COLUMN refresh_pending INTEGER NOT NULL DEFAULT 0 CHECK(refresh_pending IN (0,1));`

var (
	ErrOAuthUnavailable=errors.New("OAuth desktop client registration unavailable")
	ErrOAuthProtected=errors.New("OAuth account uses provider-owned connection settings")
	ErrOAuthReconnect=errors.New("OAuth account requires authorization again")
	ErrOAuthRateLimited=errors.New("OAuth token endpoint rate limited")
)

type mailOAuthProvider struct{
	id,imapHost,smtpHost string
	scopes []string
}

func mailProvider(id string)(mailOAuthProvider,bool){
	switch id{
	case "google":
		return mailOAuthProvider{id:id,imapHost:"imap.gmail.com",smtpHost:"smtp.gmail.com",scopes:[]string{"https://mail.google.com/"}},true
	case "microsoft":
		return mailOAuthProvider{id:id,imapHost:"outlook.office365.com",smtpHost:"smtp.office365.com",scopes:[]string{"https://outlook.office.com/IMAP.AccessAsUser.All","https://outlook.office.com/SMTP.Send","offline_access"}},true
	default:return mailOAuthProvider{},false
	}
}

func(p mailOAuthProvider) registration()(oauth.Config,error){
	if runtime.GOOS!="linux" || os.Getenv("ANDROID_ROOT")!=""{return oauth.Config{},ErrOAuthUnavailable}
	provider,ok:=oauth.LookupProvider(p.id)
	if !ok{return oauth.Config{},ErrOAuthUnavailable}
	prefix:="MILO_MAIL_"+strings.ToUpper(p.id)+"_"
	id:=strings.TrimSpace(os.Getenv(prefix+"CLIENT_ID"))
	if id==""{return oauth.Config{},ErrOAuthUnavailable}
	secret:=""
	if p.id=="google"{secret=os.Getenv(prefix+"CLIENT_SECRET")}
	return provider.Config(id,secret,"",p.scopes),nil
}

func availableOAuthProviders()[]string{
	result:=[]string{}
	for _,id:=range []string{"google","microsoft"}{
		p,_:=mailProvider(id)
		if _,err:=p.registration();err==nil{result=append(result,id)}
	}
	return result
}

// The entire record, including registration data and rotating tokens,
// belongs only to CredentialStore. The database holds an opaque key.
type mailOAuthSecret struct {
	Provider string `json:"provider"`
	Address string `json:"address"`
	ClientID string `json:"clientId"`
	ClientSecret string `json:"clientSecret,omitempty"`
	RedirectURI string `json:"redirectUri"`
	Token oauth.Token `json:"token"`
}

func(s *Store) oauthLink(ctx context.Context,id string)(provider,key string,err error){
	err=s.db.QueryRowContext(ctx,"SELECT provider,secret_id FROM mail_oauth_accounts WHERE account_id=?",id).Scan(&provider,&key)
	if errors.Is(err,sql.ErrNoRows){err=nil}
	return
}

func(s *Store) requirePasswordAccount(ctx context.Context,id string)error{
	provider,_,err:=s.oauthLink(ctx,id)
	if err!=nil{return err}
	if provider!=""{return ErrOAuthProtected}
	return nil
}

func passwordSecret(ctx context.Context,credentials CredentialStore,key string)([]byte,error){
	if credentials==nil{return nil,ErrCredentialUnavailable}
	raw,err:=credentials.Get(ctx,key)
	if err!=nil||len(raw)==0{return nil,ErrCredentialUnavailable}
	return raw,nil
}

func(s *Store) imapSecret(ctx context.Context,credentials CredentialStore,id string,c *IMAPConfig)([]byte,error){
	provider,key,err:=s.oauthLink(ctx,id)
	if err!=nil{return nil,err}
	if provider==""{c.OAuth2=false;return passwordSecret(ctx,credentials,id)}
	p,ok:=mailProvider(provider)
	if !ok||c.Host!=p.imapHost||c.Port!=993{return nil,ErrOAuthProtected}
	c.OAuth2=true
	return s.oauthAccess(ctx,credentials,id,provider,key,c.Username)
}

func(s *Store) smtpSecret(ctx context.Context,credentials CredentialStore,id,key string,c *SMTPSettings)([]byte,error){
	provider,oauthKey,err:=s.oauthLink(ctx,id)
	if err!=nil{return nil,err}
	if provider==""{c.OAuth2=false;return passwordSecret(ctx,credentials,key)}
	p,ok:=mailProvider(provider)
	if !ok||c.Host!=p.smtpHost||c.Port!=587||c.Mode!="starttls"||key!=oauthKey{return nil,ErrOAuthProtected}
	c.OAuth2=true
	return s.oauthAccess(ctx,credentials,id,provider,oauthKey,c.Username)
}

type refreshOAuthToken func(context.Context,*http.Client,oauth.Config,oauth.Token,time.Time)(oauth.Token,error)

func(s *Store) oauthAccess(ctx context.Context,credentials CredentialStore,id,provider,key,user string)([]byte,error){
	return s.oauthAccessWithRefresh(ctx,credentials,id,provider,key,user,oauth.Refresh)
}

func(s *Store) oauthAccessWithRefresh(ctx context.Context,credentials CredentialStore,id,provider,key,user string,refresh refreshOAuthToken)([]byte,error){
	// Serialize read/refresh/persist with reconnect. The second caller sees
	// a rotated token instead of sending the old refresh token again.
	s.oauthMu.Lock()
	defer s.oauthMu.Unlock()
	if err:=ctx.Err();err!=nil{return nil,err}
	var actual,actualKey string
	var pending bool
	err:=s.db.QueryRowContext(ctx,"SELECT provider,secret_id,refresh_pending FROM mail_oauth_accounts WHERE account_id=?",id).Scan(&actual,&actualKey,&pending)
	if errors.Is(err,sql.ErrNoRows){return nil,ErrOAuthReconnect}
	if err!=nil{return nil,err}
	if actual!=provider||actualKey!=key||pending{return nil,ErrOAuthReconnect}
	raw,err:=passwordSecret(ctx,credentials,key)
	if err!=nil{return nil,err}
	var secret mailOAuthSecret
	if json.Unmarshal(raw,&secret)!=nil||secret.Provider!=provider||secret.Address!=user{return nil,ErrOAuthReconnect}
	if secret.Token.Fresh(time.Now()){return []byte(secret.Token.AccessToken),nil}
	if time.Now().Before(s.oauthCooldown[key]){return nil,ErrOAuthRateLimited}
	p,ok:=mailProvider(provider)
	if !ok{return nil,ErrOAuthReconnect}
	reg,ok:=oauth.LookupProvider(provider)
	if !ok{return nil,ErrOAuthReconnect}
	config:=reg.Config(secret.ClientID,secret.ClientSecret,secret.RedirectURI,p.scopes)
	// Durable intent must precede the token endpoint request. A crash or
	// uncertain reply may mean the old refresh token has been rotated.
	// Keep the marker until the new credential is securely persisted.
	result,err:=s.db.ExecContext(ctx,"UPDATE mail_oauth_accounts SET refresh_pending=1 WHERE account_id=? AND secret_id=? AND refresh_pending=0",id,key)
	if err!=nil{return nil,err}
	if n,err:=result.RowsAffected();err!=nil||n!=1{return nil,ErrOAuthReconnect}
	next,err:=refresh(ctx,nil,config,secret.Token,time.Now())
	if err!=nil{
		// An explicit rate-limit response is the only automatically
		// retryable failure here. Other outcomes require reconnect.
		if errors.Is(err,oauth.ErrRateLimited){
			persist,cancel:=context.WithTimeout(context.WithoutCancel(ctx),3*time.Second)
			defer cancel()
			if err:=s.clearRefreshIntent(persist,id,key);err!=nil{return nil,ErrOAuthReconnect}
			if s.oauthCooldown==nil{s.oauthCooldown=make(map[string]time.Time)}
			s.oauthCooldown[key]=time.Now().Add(time.Minute)
			return nil,ErrOAuthRateLimited
		}
		return nil,ErrOAuthReconnect
	}
	if !next.Fresh(time.Now())||next.RefreshToken==""{return nil,ErrOAuthReconnect}
	secret.Token=next
	encoded,err:=json.Marshal(secret)
	if err!=nil{return nil,ErrCredentialUnavailable}
	persist,cancel:=context.WithTimeout(context.WithoutCancel(ctx),3*time.Second)
	defer cancel()
	if err:=credentials.Set(persist,key,encoded);err!=nil{return nil,ErrOAuthReconnect}
	if err:=s.clearRefreshIntent(persist,id,key);err!=nil{return nil,ErrOAuthReconnect}
	delete(s.oauthCooldown,key)
	return []byte(next.AccessToken),nil
}

func(s *Store) clearRefreshIntent(ctx context.Context,id,key string)error{
	result,err:=s.db.ExecContext(ctx,"UPDATE mail_oauth_accounts SET refresh_pending=0 WHERE account_id=? AND secret_id=? AND refresh_pending=1",id,key)
	if err!=nil{return err}
	if n,err:=result.RowsAffected();err!=nil||n!=1{return ErrOAuthReconnect}
	return nil
}

func openOAuthBrowser(location string)error{
	cmd:=exec.Command("xdg-open",location)
	if err:=cmd.Start();err!=nil{return ErrOAuthUnavailable}
	go func(){_ = cmd.Wait()}()
	return nil
}

// Verify a provider login before activating its account. Existing password
// accounts are not silently converted. A reconnect uses the exact existing
// provider and address and rotates the opaque secret pointer transactionally.
func(s *Store) persistOAuthAccount(ctx context.Context,credentials CredentialStore,p mailOAuthProvider,secret mailOAuthSecret,reconnect string)(string,error){
	s.oauthMu.Lock()
	defer s.oauthMu.Unlock()
	if credentials==nil{return "",ErrCredentialUnavailable}
	id:=reconnect
	oldKey:=""
	if id!=""{
		var address,provider string
		err:=s.db.QueryRowContext(ctx,`SELECT a.address,o.provider,o.secret_id FROM accounts a JOIN mail_oauth_accounts o ON o.account_id=a.id WHERE a.id=?`,id).Scan(&address,&provider,&oldKey)
		if err!=nil||address!=secret.Address||provider!=p.id{return "",ErrOAuthProtected}
	}else{id=rand.Text()}
	key:="oauth-"+rand.Text()
	raw,err:=json.Marshal(secret)
	if err!=nil{return "",ErrCredentialUnavailable}
	if err:=credentials.Set(ctx,key,raw);err!=nil{return "",ErrCredentialUnavailable}
	committed:=false
	defer func(){
		cleanup,cancel:=context.WithTimeout(context.WithoutCancel(ctx),3*time.Second)
		defer cancel()
		if !committed{_ = credentials.Delete(cleanup,key)}else if oldKey!=""{_ = credentials.Delete(cleanup,oldKey)}
	}()
	tx,err:=s.db.BeginTx(ctx,nil)
	if err!=nil{return "",err}
	defer tx.Rollback()
	if reconnect==""{
		if _,err:=tx.ExecContext(ctx,"INSERT INTO accounts(id,address) VALUES(?,?)",id,secret.Address);err!=nil{return "",err}
		result,err:=tx.ExecContext(ctx,`INSERT INTO imap_accounts(account_id,host,port,username) VALUES(?,?,993,?) ON CONFLICT(host,port,username) DO NOTHING`,id,p.imapHost,secret.Address)
		if err!=nil{return "",err}
		if n,err:=result.RowsAffected();err!=nil||n!=1{return "",ErrIMAPAccountExists}
		if _,err:=tx.ExecContext(ctx,"INSERT INTO mail_oauth_accounts(account_id,provider,secret_id) VALUES(?,?,?)",id,p.id,key);err!=nil{return "",err}
	}else{
		if _,err:=tx.ExecContext(ctx,"UPDATE mail_oauth_accounts SET secret_id=?,refresh_pending=0 WHERE account_id=? AND secret_id=?",key,id,oldKey);err!=nil{return "",err}
	}
	if _,err:=tx.ExecContext(ctx,`INSERT INTO smtp_accounts(account_id,host,port,username,mode,secret_id) VALUES(?,?,587,?,'starttls',?)
		ON CONFLICT(account_id) DO UPDATE SET host=excluded.host,port=excluded.port,username=excluded.username,mode=excluded.mode,secret_id=excluded.secret_id`,id,p.smtpHost,secret.Address,key);err!=nil{return "",err}
	if err:=tx.Commit();err!=nil{return "",err}
	committed=true
	delete(s.oauthCooldown,oldKey)
	s.imapPool.invalidate(id)
	return id,nil
}

func(j *accountJobs) oauthConnect(current func()(*Store,error))func(context.Context,map[string]string)error{
	return func(ctx context.Context,args map[string]string)error{
		p,ok:=mailProvider(args["provider"])
		if !ok||args["job"]==""||len(args["job"])>64||len(args["account"])>128||len(args)!=4{return invalidInput()}
		c,err:=normalizeIMAPConfig(IMAPConfig{Address:args["address"],Username:args["address"],Host:p.imapHost,Port:993,OAuth2:true})
		if err!=nil||c.Address!=c.Username{return invalidInput()}
		config,err:=p.registration()
		if err!=nil{return err}
		if j.credentials==nil{return ErrCredentialUnavailable}
		s,err:=current()
		if err!=nil{return err}
		return j.start(args["job"],"oauth",args["account"],func(ctx context.Context)(string,error){
			if args["account"]!=""{
				if _,busy:=s.inboxSyncs.LoadOrStore(args["account"],struct{}{});busy{return "",ErrIMAPSyncRunning}
				defer s.inboxSyncs.Delete(args["account"])
				provider,_,err:=s.oauthLink(ctx,args["account"])
				if err!=nil||provider!=p.id{return "",ErrOAuthProtected}
			}
			token,configured,err:=oauth.AuthorizeDesktop(ctx,config,nil,openOAuthBrowser)
			if err!=nil{return "",err}
			if token.RefreshToken==""{return "",ErrOAuthReconnect}
			verifyCtx,cancel:=context.WithTimeout(ctx,20*time.Second)
			defer cancel()
			_,closeSession,err:=openIMAPSession(verifyCtx,c,token.AccessToken,nil)
			if err!=nil{return "",err}
			closeSession()
			secret:=mailOAuthSecret{Provider:p.id,Address:c.Address,ClientID:configured.ClientID,ClientSecret:configured.ClientSecret,RedirectURI:configured.RedirectURI,Token:token}
			id,err:=s.persistOAuthAccount(ctx,j.credentials,p,secret,args["account"])
			if err!=nil{return "",err}
			j.mu.Lock()
			j.resetAccountRetryLocked(id)
			j.queueSyncLocked(id)
			j.mu.Unlock()
			return "",nil
		})
	}
}
