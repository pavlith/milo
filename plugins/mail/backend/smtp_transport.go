package backend

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

var (
	ErrSMTPRejected=errors.New("SMTP server rejected the message")
	ErrSMTPAuth=errors.New("SMTP authentication failed")
	ErrSMTPUTF8=errors.New("SMTP server does not support international envelope addresses")
)

// Never expose the server's potentially sensitive response text.
type smtpFailure struct{kind error; code int}
func (e *smtpFailure) Error()string{return e.kind.Error()}
func (e *smtpFailure) Unwrap()error{return e.kind}

func smtpStatusCode(err error)int{
	var e *textproto.Error
	if errors.As(err,&e)&&e.Code>=400&&e.Code<=599{return e.Code}
	var f *smtpFailure
	if errors.As(err,&f){return f.code}
	return 0
}

func smtpStageError(kind,errorFromServer error)error{
	return &smtpFailure{kind:kind,code:smtpStatusCode(errorFromServer)}
}

// LOGIN is used only when advertised and PLAIN is unavailable. TLS and
// the exact server hostname are checked before either credential is sent.
type smtpLogin struct{username,password,host string;step int}
func (a *smtpLogin) Start(server *smtp.ServerInfo)(string,[]byte,error){
	if !server.TLS || server.Name!=a.host{return "",nil,ErrSMTPAuth}
	a.step=0
	return "LOGIN",nil,nil
}
func (a *smtpLogin) Next(challenge []byte,more bool)([]byte,error){
	if !more{
		if a.step!=2{return nil,ErrSMTPAuth}
		return nil,nil
	}
	switch a.step{
	case 0:
		if !strings.EqualFold(strings.TrimSpace(string(challenge)),"Username:"){return nil,ErrSMTPAuth}
		a.step++;return []byte(a.username),nil
	case 1:
		if !strings.EqualFold(strings.TrimSpace(string(challenge)),"Password:"){return nil,ErrSMTPAuth}
		a.step++;return []byte(a.password),nil
	default:return nil,ErrSMTPAuth
	}
}

func smtpAuthFor(client *smtp.Client,c SMTPSettings,password string)(smtp.Auth,error){
	ok,methods:=client.Extension("AUTH")
	if !ok{return nil,ErrSMTPAuth}
	if c.OAuth2 {
		for _,method:=range strings.Fields(methods){
			if strings.EqualFold(method,"XOAUTH2"){
				return &smtpBearer{user:c.Username,token:password,host:c.Host},nil
			}
		}
		return nil,ErrOAuthUnsupported
	}
	var plain,login bool
	for _,method:=range strings.Fields(methods){
		plain=plain||strings.EqualFold(method,"PLAIN")
		login=login||strings.EqualFold(method,"LOGIN")
	}
	if plain{return smtp.PlainAuth("",c.Username,password,c.Host),nil}
	if login{return &smtpLogin{username:c.Username,password:password,host:c.Host},nil}
	return nil,ErrSMTPAuth
}

func submitSMTP(ctx context.Context,c SMTPSettings,password,from string,to []string,body []byte)error{
	return submitSMTPWithRoots(ctx,c,password,from,to,body,nil)
}

func submitSMTPWithRoots(ctx context.Context,c SMTPSettings,password,from string,to []string,body []byte,roots *x509.CertPool)error{
	if c.Mode!="tls"&&c.Mode!="starttls"{return ErrSMTPConfig}
	ctx,cancel:=context.WithTimeout(ctx,30*time.Second)
	defer cancel()
	conn,err:=(&net.Dialer{Timeout:10*time.Second}).DialContext(ctx,"tcp",net.JoinHostPort(c.Host,strconv.Itoa(int(c.Port))))
	if err!=nil{return ErrSMTPFailed}
	defer conn.Close()
	stop:=context.AfterFunc(ctx,func(){_ = conn.Close()});defer stop()
	cfg:=&tls.Config{ServerName:c.Host,MinVersion:tls.VersionTLS12,RootCAs:roots}
	var wire net.Conn=conn
	if c.Mode=="tls"{
		secure:=tls.Client(conn,cfg)
		if err:=secure.HandshakeContext(ctx);err!=nil{return ErrSMTPFailed}
		wire=secure
	}
	client,err:=smtp.NewClient(wire,c.Host)
	if err!=nil{return smtpStageError(ErrSMTPFailed,err)}
	defer client.Close()
	if c.Mode=="starttls"{
		if ok,_:=client.Extension("STARTTLS");!ok{return ErrSMTPFailed}
		if err:=client.StartTLS(cfg);err!=nil{return ErrSMTPFailed}
	}
	if state,ok:=client.TLSConnectionState();!ok||!state.HandshakeComplete||len(state.VerifiedChains)==0{return ErrSMTPFailed}
	auth,err:=smtpAuthFor(client,c,password)
	if err!=nil{return err}
	if err:=client.Auth(auth);err!=nil{return smtpStageError(ErrSMTPAuth,err)}
	needsUTF8:=strings.ContainsFunc(from,func(r rune)bool{return r>127})
	for _,address:=range to{needsUTF8=needsUTF8||strings.ContainsFunc(address,func(r rune)bool{return r>127})}
	if needsUTF8{
		if ok,_:=client.Extension("SMTPUTF8");!ok{return ErrSMTPUTF8}
	}
	if ok,value:=client.Extension("SIZE");ok{
		if limit,err:=strconv.ParseInt(strings.TrimSpace(value),10,64);err==nil&&limit>0&&int64(len(body))>limit{
			return ErrMailContentLimit
		}
	}
	if err:=client.Mail(from);err!=nil{return smtpStageError(ErrSMTPFailed,err)}
	for _,recipient:=range to{
		// Abort before DATA if any recipient is rejected; no partial send.
		if err:=client.Rcpt(recipient);err!=nil{return smtpStageError(ErrSMTPFailed,err)}
	}
	// Use textproto's dot writer explicitly: net/smtp's dataCloser
	// discards the error while closing its dot writer.
	id,err:=client.Text.Cmd("DATA")
	if err!=nil{return ErrSMTPFailed}
	client.Text.StartResponse(id)
	defer client.Text.EndResponse(id)
	if _,_,err:=client.Text.ReadResponse(354);err!=nil{return smtpStageError(ErrSMTPFailed,err)}
	data:=client.Text.DotWriter()
	if _,err:=data.Write(body);err!=nil{return ErrSMTPUncertain}
	if err:=data.Close();err!=nil{return ErrSMTPUncertain}
	if _,_,err:=client.Text.ReadResponse(250);err!=nil{
		if smtpStatusCode(err)!=0{return smtpStageError(ErrSMTPRejected,err)}
		return ErrSMTPUncertain
	}
	// The final positive DATA acknowledgement, not QUIT, is success.
	return nil
}
