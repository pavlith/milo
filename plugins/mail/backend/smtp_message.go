package backend

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"mime/multipart"
	"net/textproto"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

func prepareMail(d Draft,from string)([]string,[]byte,error){
	return prepareSubmission(d,from,rand.Text()+"@milo.local",time.Now())
}

func validEnvelopeAddress(value string) bool {
	return value!="" && len(value)<=254 && utf8.ValidString(value) &&
		!strings.ContainsFunc(value,unicode.IsControl) && !strings.ContainsAny(value,"<>")
}

func recipientKey(value string) string {
	// Domain names are case insensitive, local parts need not be.
	i:=strings.LastIndexByte(value,'@')
	if i<0{return value}
	return value[:i+1]+strings.ToLower(value[i+1:])
}

func prepareSubmission(d Draft,from,id string,now time.Time)([]string,[]byte,error){
	if !validDraft(d) || cleanMessageIdentifier(id)!=id || id=="" ||
		!utf8.ValidString(d.Subject+d.To+d.Cc+d.Bcc){return nil,nil,ErrSMTPConfig}
	var recipients []string
	var headers []string
	seen:=map[string]bool{}
	for _,field:=range []struct{name,value string}{{"To",d.To},{"Cc",d.Cc},{"Bcc",d.Bcc}}{
		if strings.TrimSpace(field.value)==""{continue}
		list,err:=mail.ParseAddressList(field.value)
		if err!=nil{return nil,nil,ErrSMTPConfig}
		var formatted []string
		for _,addr:=range list{
			if !validEnvelopeAddress(addr.Address){return nil,nil,ErrSMTPConfig}
			key:=recipientKey(addr.Address)
			if !seen[key]{seen[key]=true;recipients=append(recipients,addr.Address)}
			formatted=append(formatted,addr.String())
		}
		if field.name!="Bcc"{headers=append(headers,field.name+": "+strings.Join(formatted,",\r\n "))}
	}
	if len(recipients)==0||len(recipients)>50{return nil,nil,ErrSMTPConfig}
	a,err:=mail.ParseAddress(from)
	if err!=nil||a.Address!=from||!validEnvelopeAddress(from){return nil,nil,ErrSMTPConfig}
	var msg bytes.Buffer
	subject:=mime.QEncoding.Encode("utf-8",d.Subject)
	// Go's MIME encoder emits adjacent encoded words separated by spaces.
	// Fold between encoded words; don't split an address or encoded word.
	if strings.HasPrefix(subject,"=?"){subject=strings.ReplaceAll(subject,"?= =?","?=\r\n =?")}
	fmt.Fprintf(&msg,"From: %s\r\nDate: %s\r\nMessage-ID: <%s>\r\nSubject: %s\r\n",a.String(),now.Format(time.RFC1123Z),id,subject)
	for _,header:=range headers{fmt.Fprint(&msg,header,"\r\n")}
	if d.Response!=nil && d.Response.Mode!="forward" {
		if parent:=outgoingThreadID(d.Response.InReplyTo);parent!=""{
			fmt.Fprintf(&msg,"In-Reply-To: <%s>\r\n",parent)
		}
		var refs []string
		for _,ref:=range d.Response.References{
			if value:=outgoingThreadID(ref);value!=""{refs=append(refs,"<"+value+">")}
		}
		if len(refs)>0{fmt.Fprint(&msg,"References: ",strings.Join(refs,"\r\n "),"\r\n")}
	}
	for _,line:=range strings.Split(msg.String(),"\r\n"){
		if len(line)>998{return nil,nil,ErrSMTPConfig}
	}
	fmt.Fprint(&msg,"MIME-Version: 1.0\r\n")
	if len(d.attachments)==0 {
		fmt.Fprint(&msg,"Content-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
		w:=quotedprintable.NewWriter(&msg)
		if _,err:=w.Write([]byte(d.Body));err!=nil{return nil,nil,err}
		if err:=w.Close();err!=nil{return nil,nil,err}
	} else {
		mixed:=multipart.NewWriter(&msg)
		fmt.Fprintf(&msg,"Content-Type: multipart/mixed; boundary=%q\r\n\r\n",mixed.Boundary())
		textPart,err:=mixed.CreatePart(textproto.MIMEHeader{"Content-Type":{"text/plain; charset=UTF-8"},"Content-Transfer-Encoding":{"quoted-printable"}})
		if err!=nil{return nil,nil,err}
		w:=quotedprintable.NewWriter(textPart)
		if _,err:=w.Write([]byte(d.Body));err!=nil{return nil,nil,err}
		if err:=w.Close();err!=nil{return nil,nil,err}
		if err:=writeOutgoingParts(mixed,d.attachments);err!=nil{return nil,nil,err}
		if err:=mixed.Close();err!=nil{return nil,nil,err}
	}
	return recipients,msg.Bytes(),nil
}
