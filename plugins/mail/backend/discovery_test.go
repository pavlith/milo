package backend

import (
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
)

type discoveryTransport func(*http.Request)(*http.Response,error)
func(f discoveryTransport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}

func TestDiscoveryRegistryAndPrivacy(t *testing.T){
	client:=&http.Client{Transport:discoveryTransport(func(r *http.Request)(*http.Response,error){
		t.Fatal("known provider contacted network");return nil,nil
	})}
	got,err:=discoverMail(t.Context(),"Reader@GMAIL.COM",client,nil)
	if err!=nil||got.Provider!="google"||got.IMAP==nil||got.SMTP==nil||got.IMAP.Host!="imap.gmail.com"||got.SMTP.Auth!="oauth2"{t.Fatalf("registry: %+v %v",got,err)}
	for _,address:=range []string{"display <a@example.com>","a@127.0.0.1","a@localhost","a@example.com/path","a@bad..com"}{
		if _,_,err:=discoveryAddress(address);err==nil{t.Fatalf("accepted %q",address)}
	}
}

func TestDiscoveryISPDBAndDNSFallback(t *testing.T){
	const xmlData=`<clientConfig version="1.1"><emailProvider id="example.net">
	<domain>example.net</domain>
	<incomingServer type="imap"><hostname>insecure.example.net</hostname><port>143</port><socketType>STARTTLS</socketType><username>%EMAILADDRESS%</username><authentication>password-cleartext</authentication></incomingServer>
	<incomingServer type="imap"><hostname>imap.example.net</hostname><port>993</port><socketType>SSL</socketType><username>%EMAILLOCALPART%</username><authentication>password-cleartext</authentication></incomingServer>
	<outgoingServer type="smtp"><hostname>127.0.0.1</hostname><port>25</port><socketType>plain</socketType><username>%EMAILADDRESS%</username><authentication>password-cleartext</authentication></outgoingServer>
	</emailProvider></clientConfig>`
	client:=&http.Client{Transport:discoveryTransport(func(r *http.Request)(*http.Response,error){
		if r.URL.String()!=ispdbBase+"example.net"||strings.Contains(r.URL.String(),"private-reader"){t.Error("wrong ISPDB request")}
		return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(xmlData)),Header:make(http.Header)},nil
	})}
	lookup:=func(_ context.Context,service,proto,domain string)(string,[]*net.SRV,error){
		if proto!="tcp"||domain!="example.net."||service=="imaps"{t.Error("unexpected DNS lookup")}
		if service=="submission"{return "",[]*net.SRV{{Target:"smtp.example.net.",Port:587}},nil}
		return "",nil,nil
	}
	got,err:=discoverMail(t.Context(),"private-reader@example.net",client,lookup)
	if err!=nil||got.IMAP==nil||got.IMAP.Username!="private-reader"||got.IMAP.Source!="ispdb"||
		got.SMTP==nil||got.SMTP.Mode!="starttls"||got.SMTP.Source!="dns"||got.SMTP.Auth!="unknown"{t.Fatalf("discovery: %+v %v",got,err)}
	if result,err:=parseISPDB([]byte(xmlData),"reader@other.net","other.net");err!=nil||result.IMAP!=nil{t.Fatal("unrelated provider accepted")}
	if _,err:=parseISPDB(make([]byte,maxAutoconfigBytes+1),"reader@example.net","example.net");err==nil{t.Fatal("oversized configuration accepted")}
}

func TestDiscoveryNoRedirectAndManualFallback(t *testing.T){
	calls:=0
	client:=&http.Client{Transport:discoveryTransport(func(r *http.Request)(*http.Response,error){
		calls++
		return &http.Response{StatusCode:302,Header:http.Header{"Location":{"http://127.0.0.1/private"}},Body:io.NopCloser(strings.NewReader(""))},nil
	})}
	lookup:=func(context.Context,string,string,string)(string,[]*net.SRV,error){return "",[]*net.SRV{{Target:".",Port:0}},nil}
	got,err:=discoverMail(t.Context(),"a@example.net",client,lookup)
	if err!=nil||calls!=1||got.IMAP!=nil||got.SMTP!=nil{t.Fatalf("manual fallback: %+v %v",got,err)}
}
