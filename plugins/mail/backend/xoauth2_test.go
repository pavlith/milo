package backend

import (
	"bytes"
	"errors"
	"net/smtp"
	"testing"
)

func TestOAuthTransportSelection(t *testing.T){
	imapAuth:=&imapBearer{user:"user@example.invalid",token:"fixture-token"}
	mechanism,response,err:=imapAuth.Start()
	if err!=nil||mechanism!="XOAUTH2"||!bytes.Equal(response,[]byte("user=user@example.invalid\x01auth=Bearer fixture-token\x01\x01")){t.Fatal("invalid SASL response")}
	if response,err:=imapAuth.Next([]byte("provider error"));err!=nil||len(response)!=0{t.Fatal("challenge not acknowledged")}
	if _,err:=imapAuth.Next([]byte("second challenge"));!errors.Is(err,ErrIMAPLogin){t.Fatal("multiple challenge accepted")}
	auth:=&smtpBearer{user:"user@example.invalid",token:"fixture-token",host:"smtp.example.invalid"}
	for _,server:=range []*smtp.ServerInfo{{Name:"smtp.example.invalid",TLS:false},{Name:"other.example.invalid",TLS:true}}{
		if _,_,err:=auth.Start(server);!errors.Is(err,ErrSMTPAuth){t.Fatal("bearer sent to unverified SMTP host")}
	}
	if mech,_,err:=auth.Start(&smtp.ServerInfo{Name:"smtp.example.invalid",TLS:true});err!=nil||mech!="XOAUTH2"{t.Fatal("verified SMTP rejected")}
	pool:=newIMAPSessionPool()
	defer pool.close()
	config:=IMAPConfig{Host:"mail.example.invalid",Username:"user",Port:993}
	passwordKey:=pool.key(config,"fixture",nil)
	config.OAuth2=true
	if passwordKey==pool.key(config,"fixture",nil){t.Fatal("pool reused different auth mode")}
}
