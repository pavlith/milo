package backend

import (
	"errors"
	"net/smtp"
	"strings"

	"github.com/pavlith/milo/sdk/go/oauth"
)

var ErrOAuthUnsupported = errors.New("server does not advertise XOAUTH2")

// A bearer token is never passed through LOGIN or PLAIN. Servers may
// challenge with an error JSON after the initial response; acknowledge
// once with an empty response, without returning or logging its contents.
type imapBearer struct {
	user,token string
	challenged bool
}

func (a *imapBearer) Start()(string,[]byte,error){
	a.challenged=false
	response,err:=oauth.XOAuth2(a.user,a.token)
	return "XOAUTH2",response,err
}

func(a *imapBearer) Next(_ []byte)([]byte,error){
	if a.challenged{return nil,ErrIMAPLogin}
	a.challenged=true
	return []byte{},nil
}

type smtpBearer struct {
	user,token,host string
	challenged bool
}

func(a *smtpBearer) Start(server *smtp.ServerInfo)(string,[]byte,error){
	if !server.TLS||!strings.EqualFold(server.Name,a.host){return "",nil,ErrSMTPAuth}
	a.challenged=false
	response,err:=oauth.XOAuth2(a.user,a.token)
	return "XOAUTH2",response,err
}

func(a *smtpBearer) Next(_ []byte,more bool)([]byte,error){
	if !more{return nil,nil}
	if a.challenged{return nil,ErrSMTPAuth}
	a.challenged=true
	return []byte{},nil
}
