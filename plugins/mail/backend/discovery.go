package backend

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const ispdbBase = "https://autoconfig.thunderbird.net/v1.1/"
const maxAutoconfigBytes = 64 << 10

type discoveredServer struct {
	Host string `json:"host"`
	Port uint16 `json:"port"`
	Username string `json:"username"`
	Mode string `json:"mode"`
	Source string `json:"source"`
	Auth string `json:"auth"`
}

type accountDiscovery struct {
	Domain string `json:"domain"`
	Provider string `json:"provider,omitempty"`
	IMAP *discoveredServer `json:"imap,omitempty"`
	SMTP *discoveredServer `json:"smtp,omitempty"`
}

func discoveryDomain(value string) bool {
	if len(value)>253 || !strings.Contains(value,".") || net.ParseIP(value)!=nil{return false}
	for _,label:=range strings.Split(value,"."){
		if !hostLabel.MatchString(label){return false}
	}
	return true
}

func discoveryAddress(raw string)(address,domain string,err error){
	address=strings.TrimSpace(raw)
	parsed,e:=mail.ParseAddress(address)
	if e!=nil||parsed.Address!=address||len(address)>254{return "","",ErrInvalidIMAPAccount}
	localPart,domain,ok:=strings.Cut(address,"@")
	if !ok||localPart==""||strings.Contains(domain,"@"){return "","",ErrInvalidIMAPAccount}
	domain=strings.ToLower(domain)
	if !discoveryDomain(domain){return "","",ErrInvalidIMAPAccount}
	return address,domain,nil
}

func knownMailDiscovery(address,domain string)(accountDiscovery,bool){
	provider:=""
	switch domain {
	case "gmail.com","googlemail.com":provider="google"
	case "outlook.com","hotmail.com","live.com","msn.com":provider="microsoft"
	}
	p,ok:=mailProvider(provider)
	if !ok{return accountDiscovery{},false}
	return accountDiscovery{Domain:domain,Provider:provider,
		IMAP:&discoveredServer{Host:p.imapHost,Port:993,Username:address,Mode:"tls",Source:"registry",Auth:"oauth2"},
		SMTP:&discoveredServer{Host:p.smtpHost,Port:587,Username:address,Mode:"starttls",Source:"registry",Auth:"oauth2"}},true
}

type configServer struct {
	Type string `xml:"type,attr"`
	Hostname string `xml:"hostname"`
	Port uint16 `xml:"port"`
	Socket string `xml:"socketType"`
	Username string `xml:"username"`
	Auth []string `xml:"authentication"`
}

type configProvider struct {
	Domains []string `xml:"domain"`
	Incoming []configServer `xml:"incomingServer"`
	Outgoing []configServer `xml:"outgoingServer"`
}

func parseConfigServer(raw configServer,address,kind string)*discoveredServer{
	if raw.Type!=kind||raw.Port==0{return nil}
	mode:=""
	switch raw.Socket{
	case "SSL":mode="tls"
	case "STARTTLS":if kind=="smtp"{mode="starttls"}
	}
	if mode==""{return nil}
	host:=strings.ToLower(strings.TrimSuffix(strings.TrimSpace(raw.Hostname),"."))
	if !discoveryDomain(host){return nil}
	username:=""
	switch strings.TrimSpace(raw.Username){
	case "%EMAILADDRESS%":username=address
	case "%EMAILLOCALPART%":username,_,_=strings.Cut(address,"@")
	}
	if username==""{return nil}
	auth:=""
	for _,method:=range raw.Auth {
		switch strings.ToLower(strings.TrimSpace(method)){
		case "password-cleartext":if auth==""{auth="password"}
		case "oauth2":auth="oauth2"
		}
	}
	if auth==""{return nil}
	return &discoveredServer{Host:host,Port:raw.Port,Username:username,Mode:mode,Source:"ispdb",Auth:auth}
}

func parseISPDB(raw []byte,address,domain string)(accountDiscovery,error){
	result:=accountDiscovery{Domain:domain}
	if len(raw)>maxAutoconfigBytes{return result,errors.New("mail configuration too large")}
	var doc struct{
		XMLName xml.Name `xml:"clientConfig"`
		Version string `xml:"version,attr"`
		Providers []configProvider `xml:"emailProvider"`
	}
	if err:=xml.Unmarshal(raw,&doc);err!=nil||doc.Version!="1.1"{return result,errors.New("invalid mail configuration")}
	for _,p:=range doc.Providers{
		match:=false
		for _,d:=range p.Domains{if strings.EqualFold(strings.TrimSpace(d),domain){match=true;break}}
		if !match{continue}
		for _,server:=range p.Incoming{
			if result.IMAP==nil{result.IMAP=parseConfigServer(server,address,"imap")}
		}
		for _,server:=range p.Outgoing{
			if result.SMTP==nil{result.SMTP=parseConfigServer(server,address,"smtp")}
		}
		break
	}
	return result,nil
}

// Only the mailbox domain leaves Milo. Do not fetch arbitrary URLs from
// provider XML, follow redirects, or transmit the full mailbox address.
func fetchISPDB(ctx context.Context,client *http.Client,address,domain string)(accountDiscovery,error){
	if client==nil{client=http.DefaultClient}
	safe:=*client
	safe.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
	req,err:=http.NewRequestWithContext(ctx,http.MethodGet,ispdbBase+domain,nil)
	if err!=nil{return accountDiscovery{},err}
	req.Header.Set("Accept","application/xml, text/xml")
	resp,err:=safe.Do(req)
	if err!=nil{return accountDiscovery{},err}
	defer resp.Body.Close()
	if resp.StatusCode!=http.StatusOK{return accountDiscovery{},errors.New("mail configuration unavailable")}
	raw,err:=io.ReadAll(io.LimitReader(resp.Body,maxAutoconfigBytes+1))
	if err!=nil{return accountDiscovery{},err}
	return parseISPDB(raw,address,domain)
}

type srvLookup func(context.Context,string,string,string)(string,[]*net.SRV,error)

func discoverSRV(ctx context.Context,lookup srvLookup,address,domain,service,mode string)*discoveredServer{
	_,records,err:=lookup(ctx,service,"tcp",domain+".")
	if err!=nil{return nil}
	for _,record:=range records{
		if record==nil{continue}
		if record.Target=="."{return nil}
		host:=strings.ToLower(strings.TrimSuffix(record.Target,"."))
		if record.Port!=0&&discoveryDomain(host){
			return &discoveredServer{Host:host,Port:record.Port,Username:address,Mode:mode,Source:"dns",Auth:"unknown"}
		}
	}
	return nil
}

func discoverMail(ctx context.Context,address string,client *http.Client,lookup srvLookup)(accountDiscovery,error){
	address,domain,err:=discoveryAddress(address)
	if err!=nil{return accountDiscovery{},err}
	if known,ok:=knownMailDiscovery(address,domain);ok{return known,nil}
	ctx,cancel:=context.WithTimeout(ctx,7*time.Second)
	defer cancel()
	ispCtx,stop:=context.WithTimeout(ctx,3*time.Second)
	result,err:=fetchISPDB(ispCtx,client,address,domain)
	stop()
	if err!=nil{result=accountDiscovery{Domain:domain}}
	if lookup==nil{lookup=net.DefaultResolver.LookupSRV}
	type answer struct{kind string;server *discoveredServer}
	replies:=make(chan answer,2)
	pending:=0
	if result.IMAP==nil{
		pending++
		go func(){replies<-answer{"imap",discoverSRV(ctx,lookup,address,domain,"imaps","tls")}}()
	}
	if result.SMTP==nil{
		pending++
		go func(){
			server:=discoverSRV(ctx,lookup,address,domain,"submissions","tls")
			if server==nil{server=discoverSRV(ctx,lookup,address,domain,"submission","starttls")}
			replies<-answer{"smtp",server}
		}()
	}
	for range pending{
		select{
		case reply:=<-replies:
			if reply.kind=="imap"{result.IMAP=reply.server}else{result.SMTP=reply.server}
		case <-ctx.Done():return result,nil
		}
	}
	return result,nil
}

func accountDiscoveryData(current func()(*Store,error))func(context.Context,json.RawMessage)(any,error){
	return func(ctx context.Context,raw json.RawMessage)(any,error){
		var req struct{Address string `json:"address"`}
		if protocol.Decode(raw,&req)!=nil{return nil,invalidInput()}
		if _,_,err:=discoveryAddress(req.Address);err!=nil{return nil,invalidInput()}
		if _,err:=current();err!=nil{return nil,err}
		return discoverMail(ctx,req.Address,nil,nil)
	}
}
