package agent

import (
 "context"
 "crypto"
 "crypto/rand"
 "crypto/rsa"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/base64"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "math/big"
 "net"
 "net/http"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync"
 "time"

 "github.com/google/uuid"
)

const issuer = "https://auth.openai.com"
const resource = "https://api.openai.com/v1"
const dynamicClient = "dynamic_agent_client"
const planScope = "chatgpt.tokens.use.direct"
const requestedScopes = "openid profile email offline_access resource.invoke chatgpt.tokens.use.direct"

var errAuth = errors.New("ChatGPT sign-in or session validation failed")
var errConsent = errors.New("ChatGPT plan usage permission is missing")

type tokens struct {
 Access string `json:"access_token"`
 Refresh string `json:"refresh_token"`
 ID string `json:"id_token"`
 Type string `json:"token_type"`
 Scope string `json:"scope"`
 Expires int64 `json:"expires_in"`
}
type account struct {
 ClientID string `json:"clientId"`
 Subject string `json:"subject"`
 Email string `json:"email"`
 Tokens tokens `json:"tokens"`
 Expiry time.Time `json:"expiry"`
}
type accountFile struct {
 HostID string `json:"hostId"`
 Accounts []account `json:"accounts"`
}
type accountStore struct {
 directory string
 client *http.Client
}
type accountSummary struct {
 ClientID string `json:"clientId"`
 Email string `json:"email"`
 Connected bool `json:"connected"`
}
func (s *accountStore) path() string { return filepath.Join(s.directory, "ai-chatgpt", "accounts.json") }
func (s *accountStore) load() (accountFile,error) {
 var f accountFile
 path := s.path()
 info,err := os.Lstat(path)
 if errors.Is(err,os.ErrNotExist) {
  f.HostID = "urn:uuid:"+uuid.NewString()
  f.Accounts = []account{}
  return f,s.save(f)
 }
 if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() & 0077 != 0 || info.Size() > 2<<20 { return f,errAuth }
 data,err := os.ReadFile(path)
 if err != nil || json.Unmarshal(data,&f) != nil || !strings.HasPrefix(f.HostID,"urn:uuid:") || len(f.Accounts)>32 { return f,errAuth }
 if _,err:=uuid.Parse(strings.TrimPrefix(f.HostID,"urn:uuid:")); err!=nil { return f,errAuth }
 return f,nil
}
func (s *accountStore) save(f accountFile) error {
 dir := filepath.Dir(s.path())
 if os.MkdirAll(dir,0700)!=nil { return errAuth }
 info,err:=os.Lstat(dir)
 if err!=nil || !info.IsDir() || info.Mode().Perm() & 0077 != 0 { return errAuth }
 data,err:=json.Marshal(f)
 if err!=nil || len(data)>2<<20 { return errAuth }
 file,err:=os.CreateTemp(dir,".accounts-*")
 if err!=nil { return errAuth }
 defer os.Remove(file.Name())
 _,err=file.Write(data)
 if err==nil { err=file.Sync() }
 closeErr:=file.Close()
 if err!=nil || closeErr!=nil || os.Rename(file.Name(),s.path())!=nil { return errAuth }
 return nil
}
func (f accountFile) index(id string) int {
 for i,a:=range f.Accounts { if a.ClientID==id {return i} }
 return -1
}
func hasScope(scope,required string) bool {
 for _,v:=range strings.Fields(scope) { if v==required {return true} }
 return false
}
func validTokens(t tokens) bool {
 return strings.EqualFold(t.Type,"Bearer") && t.Access!="" && len(t.Access)<=32768 &&
 t.Refresh!="" && len(t.Refresh)<=32768 && t.Expires>0 && t.Expires<=86400 &&
 hasScope(t.Scope,planScope) && hasScope(t.Scope,"resource.invoke") && hasScope(t.Scope,"offline_access")
}
func randomValue() (string,error) {
 var b [32]byte
 if _,err:=rand.Read(b[:]);err!=nil {return "",errAuth}
 return base64.RawURLEncoding.EncodeToString(b[:]),nil
}
func (s *accountStore) request(ctx context.Context, method, endpoint string, form url.Values, bearer string, out any) error {
 var body io.Reader
 if form!=nil {body=strings.NewReader(form.Encode())}
 req,err:=http.NewRequestWithContext(ctx,method,endpoint,body)
 if err!=nil {return errAuth}
 if form!=nil {req.Header.Set("Content-Type","application/x-www-form-urlencoded")}
 if bearer!="" {req.Header.Set("Authorization","Bearer "+bearer)}
 res,err:=s.client.Do(req)
 if err!=nil {if ctx.Err()!=nil{return ctx.Err()};return errAuth}
 defer res.Body.Close()
 if res.StatusCode!=http.StatusOK {return errAuth}
 if out==nil {return nil}
 data,err:=io.ReadAll(io.LimitReader(res.Body, (1<<20)+1))
 if err!=nil || len(data)>1<<20 || json.Unmarshal(data,out)!=nil {return errAuth}
 return nil
}
type discovery struct {
 Issuer string `json:"issuer"`
 JWKS string `json:"jwks_uri"`
 Revoke string `json:"revocation_endpoint"`
}
func (s *accountStore) discovery(ctx context.Context) (discovery,error) {
 var d discovery
 err:=s.request(ctx,"GET",issuer+"/.well-known/openid-configuration",nil,"",&d)
 if err!=nil || d.Issuer!=issuer || d.JWKS!=issuer+"/.well-known/jwks.json" ||
 d.Revoke!=issuer+"/api/accounts/oauth/revoke" {return d,errAuth}
 return d,nil
}
type identity struct {
 Issuer string `json:"iss"`
 Subject string `json:"sub"`
 Audience json.RawMessage `json:"aud"`
 Nonce string `json:"nonce"`
 Email string `json:"email"`
 Expires int64 `json:"exp"`
 Issued int64 `json:"iat"`
 NotBefore int64 `json:"nbf"`
 AuthorizedParty string `json:"azp"`
}
type jwk struct {
 Kid string `json:"kid"`
 Kty string `json:"kty"`
 Alg string `json:"alg"`
 Use string `json:"use"`
 N string `json:"n"`
 E string `json:"e"`
}
func verifyIdentity(raw,clientID,nonce string,keys []jwk,now time.Time) (identity,error) {
 var id identity
 parts:=strings.Split(raw,".")
 if len(parts)!=3 || len(raw)>32768 {return id,errAuth}
 decode:=base64.RawURLEncoding.DecodeString
 head,e1:=decode(parts[0]); claims,e2:=decode(parts[1]); sig,e3:=decode(parts[2])
 var header struct {Alg string `json:"alg"`; Kid string `json:"kid"`}
 if e1!=nil || e2!=nil || e3!=nil || json.Unmarshal(head,&header)!=nil || header.Alg!="RS256" || header.Kid=="" {return id,errAuth}
 digest:=sha256.Sum256([]byte(parts[0]+"."+parts[1]))
 verified:=false
 for _,key:=range keys {
  if key.Kid!=header.Kid || key.Kty!="RSA" || (key.Alg!="" && key.Alg!="RS256") || (key.Use!="" && key.Use!="sig") {continue}
  n,e1:=decode(key.N); e,e2:=decode(key.E)
  if e1!=nil || e2!=nil || len(e)==0 || len(e)>4 || len(n)<256 || len(n)>1024 {continue}
  exponent:=new(big.Int).SetBytes(e)
  if !exponent.IsInt64() || exponent.Int64()<3 || exponent.Int64()>2147483647 {continue}
  public:=rsa.PublicKey{N:new(big.Int).SetBytes(n), E:int(exponent.Int64())}
  if rsa.VerifyPKCS1v15(&public,crypto.SHA256,digest[:],sig)==nil {verified=true;break}
 }
 if !verified || json.Unmarshal(claims,&id)!=nil {return id,errAuth}
 var audience []string
 if json.Unmarshal(id.Audience,&audience)!=nil {
  var single string
  if json.Unmarshal(id.Audience,&single)!=nil {return id,errAuth}
  audience=[]string{single}
 }
 found:=false
 for _,a:=range audience {if a==clientID {found=true}}
 if !found || (len(audience)>1 && id.AuthorizedParty!=clientID) || (id.AuthorizedParty!="" && id.AuthorizedParty!=clientID) ||
 id.Issuer!=issuer || id.Subject=="" || len(id.Subject)>512 || len(id.Email)>512 ||
 id.Nonce!=nonce || id.Expires<=now.Unix()-5 || id.Issued<=0 || id.Issued>now.Unix()+5 ||
 id.NotBefore>now.Unix()+5 {return id,errAuth}
 return id,nil
}
func (w *Workbench) ChatGPTAccounts(ctx context.Context) (string,error) {
 if w.accounts==nil {return "[]",nil}
 s:=w.accounts
 unlock,err:=s.lock(ctx);if err!=nil{return "",err};defer unlock()
 f,err:=s.load();if err!=nil{return "",err}
 result:=make([]accountSummary,0,len(f.Accounts))
 for _,a:=range f.Accounts {result=append(result,accountSummary{a.ClientID,a.Email,validTokens(a.Tokens)})}
 data,err:=json.Marshal(result);return string(data),err
}
func (w *Workbench) ChatGPTSignIn(ctx context.Context, clientID string) (string,error) {
 if w.accounts==nil {return "",errConfig}
 s:=w.accounts
 ctx,cancel:=context.WithTimeout(ctx,5*time.Minute);defer cancel()
 unlock,err:=s.lock(ctx);if err!=nil{return "",err};defer unlock()
 f,err:=s.load();if err!=nil{return "",err}
 index:=f.index(clientID)
 if clientID!="" && index<0 {return "",errAuth}
 if clientID=="" && len(f.Accounts)>=32 {return "",errAuth}
 state,err:=randomValue();if err!=nil{return "",err}
 nonce,err:=randomValue();if err!=nil{return "",err}
 verifier,err:=randomValue();if err!=nil{return "",err}
 challenge:=sha256.Sum256([]byte(verifier))
 listener,err:=net.Listen("tcp4","127.0.0.1:0");if err!=nil{return "",errAuth}
 defer listener.Close()
 redirect:="http://"+listener.Addr().String()+"/auth/callback"
 type callback struct {code,clientID string; denied bool}
 received:=make(chan callback,1)
 var once sync.Once
 mux:=http.NewServeMux()
 mux.HandleFunc("/auth/callback",func(rw http.ResponseWriter,r *http.Request){
  rw.Header().Set("Cache-Control","no-store")
  rw.Header().Set("Referrer-Policy","no-referrer")
  rw.Header().Set("Content-Type","text/plain; charset=utf-8")
  q:=r.URL.Query()
  if r.Method!="GET" || r.Host!=listener.Addr().String() || subtle.ConstantTimeCompare([]byte(q.Get("state")),[]byte(state))!=1 {
   http.Error(rw,"Invalid sign-in callback.",http.StatusBadRequest);return
  }
  once.Do(func(){received<-callback{q.Get("code"),q.Get("client_id"),q.Get("error")!=""}})
  fmt.Fprint(rw,"Return to Milo to finish sign-in.")
 })
 server:=&http.Server{Handler:mux,ReadHeaderTimeout:5*time.Second,WriteTimeout:5*time.Second,MaxHeaderBytes:16384}
 go func(){_ = server.Serve(listener)}()
 defer server.Close()
 q:=url.Values{"client_id":{dynamicClient},"agent_name_hint":{"Milo"},"ext_agent_host_id":{f.HostID},"response_type":{"code"},
 "redirect_uri":{redirect},"scope":{requestedScopes},"resource":{resource},"state":{state},"nonce":{nonce},
 "code_challenge_method":{"S256"},"code_challenge":{base64.RawURLEncoding.EncodeToString(challenge[:])}}
 if index>=0 {q.Set("client_id",clientID);q.Del("agent_name_hint")}
 // Launch the system browser, not an embedded login page. No tokens in URL.
 cmd:=exec.CommandContext(ctx,"xdg-open",issuer+"/api/accounts/authorize?"+q.Encode())
 // Do not leak Milo provider credentials to the browser launcher.
 for _,entry:=range os.Environ(){if !strings.HasPrefix(entry,"MILO_AI_"){cmd.Env=append(cmd.Env,entry)}}
 if cmd.Start()!=nil {return "",errAuth}
 go func(){_ = cmd.Wait()}()
 var cb callback
 select {case cb=<-received:case <-ctx.Done():return "",ctx.Err()}
 if cb.denied || cb.code=="" || len(cb.code)>8192 {return "",errConsent}
 if index<0 {
  clientID=cb.clientID
  if !strings.HasPrefix(clientID,"oaiapp_") || len(clientID)>256 || f.index(clientID)>=0 {return "",errAuth}
 } else if cb.clientID!="" && cb.clientID!=clientID {return "",errAuth}
 var token tokens
 err=s.request(ctx,"POST",issuer+"/api/accounts/oauth/token",url.Values{"grant_type":{"authorization_code"},"client_id":{clientID},"code":{cb.code},"code_verifier":{verifier},"redirect_uri":{redirect},"resource":{resource}},"",&token)
 if err!=nil{return "",err}
 if !validTokens(token){return "",errConsent}
 d,err:=s.discovery(ctx);if err!=nil{return "",err}
 var keys struct {Keys []jwk `json:"keys"`}
 if s.request(ctx,"GET",d.JWKS,nil,"",&keys)!=nil{return "",errAuth}
 id,err:=verifyIdentity(token.ID,clientID,nonce,keys.Keys,time.Now())
 if err!=nil || (index>=0 && f.Accounts[index].Subject!=id.Subject) {return "",errAuth}
 a:=account{ClientID:clientID,Subject:id.Subject,Email:id.Email,Tokens:token,Expiry:time.Now().Add(time.Duration(token.Expires)*time.Second)}
 if index<0 {f.Accounts=append(f.Accounts,a)} else {f.Accounts[index]=a}
 if ctx.Err()!=nil{return "",ctx.Err()}
 if s.save(f)!=nil{return "",errAuth}
 return clientID,nil
}
func (s *accountStore) access(ctx context.Context, clientID string) (string,error) {
 unlock,err:=s.lock(ctx);if err!=nil{return "",err};defer unlock()
 f,err:=s.load();if err!=nil{return "",err}
 i:=f.index(clientID)
 if i<0 || !validTokens(f.Accounts[i].Tokens){return "",errConsent}
 a:=f.Accounts[i]
 if time.Until(a.Expiry)>time.Minute {return a.Tokens.Access,nil}
 var token tokens
 if err:=s.request(ctx,"POST",issuer+"/api/accounts/oauth/token",url.Values{"grant_type":{"refresh_token"},"client_id":{clientID},"refresh_token":{a.Tokens.Refresh},"resource":{resource}},"",&token);err!=nil{return "",err}
 if token.Scope=="" {token.Scope=a.Tokens.Scope}
 // Keep the original verified identity token; refresh is not a new sign-in.
 token.ID=a.Tokens.ID
 if !validTokens(token) {return "",errConsent}
 a.Tokens=token;a.Expiry=time.Now().Add(time.Duration(token.Expires)*time.Second)
 f.Accounts[i]=a
 if s.save(f)!=nil{return "",errAuth}
 return a.Tokens.Access,nil
}
func (w *Workbench) ChatGPTSignOut(ctx context.Context, clientID string) (bool,error) {
 if w.accounts==nil{return false,errConfig}
 s:=w.accounts
 unlock,err:=s.lock(ctx);if err!=nil{return false,err};defer unlock()
 f,err:=s.load();if err!=nil{return false,err}
 i:=f.index(clientID);if i<0{return false,errAuth}
 a:=f.Accounts[i];revoked:=a.Tokens.Refresh==""
 if !revoked {
  d,e:=s.discovery(ctx)
  if e==nil {revoked=s.request(ctx,"POST",d.Revoke,url.Values{"token":{a.Tokens.Refresh},"token_type_hint":{"refresh_token"},"client_id":{clientID}},"",nil)==nil}
 }
 a.Tokens=tokens{};a.Expiry=time.Time{};f.Accounts[i]=a
 if s.save(f)!=nil{return false,errAuth}
 return revoked,nil
}
type subscriptionModel struct {Slug string `json:"slug"`; Name string `json:"display_name"`; Visibility string `json:"visibility"`}
func (w *Workbench) ChatGPTModels(ctx context.Context,clientID string) (string,error) {
 if w.accounts==nil{return "",errConfig}
 token,err:=w.accounts.access(ctx,clientID);if err!=nil{return "",err}
 var catalog struct {Models []subscriptionModel `json:"models"`}
 if err=w.accounts.request(ctx,"GET",resource+"/models",nil,token,&catalog);err!=nil{return "",err}
 result:=make([]subscriptionModel,0)
 for _,m:=range catalog.Models {if m.Visibility=="list" && boundedText(m.Slug,200) && boundedText(m.Name,200) {result=append(result,m)}}
 data,err:=json.Marshal(result);return string(data),err
}
