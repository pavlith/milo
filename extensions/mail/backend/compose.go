package backend

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/protocol"
)

var (
	ErrSMTPConfig = errors.New("SMTP settings unavailable or invalid")
	ErrSMTPFailed = errors.New("SMTP submission failed before DATA")
	ErrSMTPUncertain = errors.New("SMTP delivery uncertain; do not retry automatically")
)

type Draft struct {
	ID string `json:"id"`
	Account string `json:"account"`
	To string `json:"to"`
	Cc string `json:"cc"`
	Bcc string `json:"bcc"`
	Subject string `json:"subject"`
	Body string `json:"body"`
	State string `json:"state"`
	Updated int64 `json:"updated"`
	Version int64 `json:"version"`
}

type SMTPSettings struct {
	Host string `json:"host"`
	Port uint16 `json:"port"`
	Username string `json:"username"`
	Mode string `json:"mode"`
}

const draftColumns = "id,account_id,recipients,cc,bcc,subject,body,state,updated,version"

func scanDraft(row interface{ Scan(...any) error }) (Draft,error) {
	var d Draft
	err:=row.Scan(&d.ID,&d.Account,&d.To,&d.Cc,&d.Bcc,&d.Subject,&d.Body,&d.State,&d.Updated,&d.Version)
	return d,err
}

func (s *Store) draft(ctx context.Context,id string)(Draft,error) {
	return scanDraft(s.db.QueryRowContext(ctx,"SELECT "+draftColumns+" FROM mail_drafts WHERE id=?",id))
}

func (s *Store) drafts(ctx context.Context,after string)([]Draft,error) {
	rows,err:=s.db.QueryContext(ctx,"SELECT id,account_id,'','','',subject,'',state,updated,version FROM mail_drafts WHERE (?='' OR (updated,id)<(SELECT updated,id FROM mail_drafts WHERE id=?)) ORDER BY updated DESC,id DESC LIMIT 21",after,after)
	if err!=nil{return nil,err}
	defer rows.Close()
	result:=make([]Draft,0,21)
	for rows.Next(){ d,err:=scanDraft(rows);if err!=nil{return nil,err};result=append(result,d) }
	return result,rows.Err()
}

func validDraft(d Draft) bool {
	return d.ID!="" && len(d.ID)<=64 && d.Account!="" && len(d.Account)<=128 && d.Version>=0 &&
		len(d.To)<=512 && len(d.Cc)<=512 && len(d.Bcc)<=512 && len(d.Subject)<=512 && len(d.Body)<=5000 &&
		utf8.ValidString(d.Body) && !strings.ContainsRune(d.Body,0) &&
		!strings.ContainsFunc(d.To+d.Cc+d.Bcc+d.Subject,unicode.IsControl)
}

// Compare-and-swap prevents a second editor from overwriting a newer draft.
func (s *Store) saveDraft(ctx context.Context,d Draft) error {
	if !validDraft(d){return invalidInput()}
	var result sql.Result
	var err error
	if d.Version==0 {
		result,err=s.db.ExecContext(ctx,`INSERT INTO mail_drafts(id,account_id,recipients,cc,bcc,subject,body,updated) VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING`,d.ID,d.Account,d.To,d.Cc,d.Bcc,d.Subject,d.Body,time.Now().Unix())
	}else{
		result,err=s.db.ExecContext(ctx,`UPDATE mail_drafts SET account_id=?,recipients=?,cc=?,bcc=?,subject=?,body=?,updated=?,version=version+1 WHERE id=? AND version=? AND state='draft'`,d.Account,d.To,d.Cc,d.Bcc,d.Subject,d.Body,time.Now().Unix(),d.ID,d.Version)
	}
	if err!=nil{return err}
	if n,err:=result.RowsAffected();err!=nil||n!=1{return invalidInput()}
	return nil
}

func (j *accountJobs) draftSave(current func()(*Store,error)) func(context.Context,map[string]string)error {
	return func(ctx context.Context,args map[string]string)error{
		if len(args)<1||len(args)>16{return invalidInput()}
		var raw strings.Builder
		for n:=0;n<len(args);n++{p,ok:=args["part"+strconv.Itoa(n)];if !ok||len(p)>512{return invalidInput()};raw.WriteString(p)}
		var d Draft
		if protocol.Decode(json.RawMessage(raw.String()),&d)!=nil{return invalidInput()}
		s,err:=current();if err!=nil{return err}
		if err:=s.saveDraft(ctx,d);err!=nil{return err}
		j.changed();return nil
	}
}

func (s *Store) smtpSettings(ctx context.Context,account string)(SMTPSettings,string,error){
	var c SMTPSettings;var secret string
	err:=s.db.QueryRowContext(ctx,"SELECT host,port,username,mode,secret_id FROM smtp_accounts WHERE account_id=?",account).Scan(&c.Host,&c.Port,&c.Username,&c.Mode,&secret)
	return c,secret,err
}

func (j *accountJobs) smtpSave(current func()(*Store,error))func(context.Context,map[string]string)error{
	return func(ctx context.Context,args map[string]string)error{
		account,mode,password:=args["account"],args["mode"],args["password"]
		port,err:=strconv.ParseUint(args["port"],10,16)
		if len(args)!=7||err!=nil||port==0||account==""||len(account)>128||args["job"]==""||len(args["job"])>64||password==""||len(password)>512||strings.ContainsAny(password,"\r\n\x00")||(mode!="tls"&&mode!="starttls"){return invalidInput()}
		s,err:=current();if err!=nil{return err}
		return j.start(args["job"],"smtp",account,func(ctx context.Context)(string,error){
			if j.credentials==nil{return "",ErrCredentialUnavailable}
			var address string
			if err:=s.db.QueryRowContext(ctx,"SELECT a.address FROM accounts a JOIN imap_accounts i ON i.account_id=a.id WHERE a.id=?",account).Scan(&address);err!=nil{return "",ErrSMTPConfig}
			c,err:=normalizeIMAPConfig(IMAPConfig{Address:address,Host:args["host"],Port:uint16(port),Username:args["username"]})
			if err!=nil{return "",ErrSMTPConfig}
			_,old,_:=s.smtpSettings(ctx,account)
			key:="smtp-"+rand.Text()
			if err:=j.credentials.Set(ctx,key,[]byte(password));err!=nil{return "",ErrCredentialUnavailable}
			_,err=s.db.ExecContext(ctx,`INSERT INTO smtp_accounts(account_id,host,port,username,mode,secret_id) VALUES(?,?,?,?,?,?) ON CONFLICT(account_id) DO UPDATE SET host=excluded.host,port=excluded.port,username=excluded.username,mode=excluded.mode,secret_id=excluded.secret_id`,account,c.Host,c.Port,c.Username,mode,key)
			cleanup,cancel:=context.WithTimeout(context.WithoutCancel(ctx),3*time.Second)
			defer cancel()
			if err!=nil{_ = j.credentials.Delete(cleanup,key);return "",err}
			if old!=""{_ = j.credentials.Delete(cleanup,old)}
			return "",nil
		})
	}
}

func prepareMail(d Draft,from string)([]string,[]byte,error){
	if !validDraft(d){return nil,nil,ErrSMTPConfig}
	var recipients []string
	var headers []string
	for _,field:=range []struct{name,value string}{{"To",d.To},{"Cc",d.Cc},{"Bcc",d.Bcc}}{
		if strings.TrimSpace(field.value)==""{continue}
		list,err:=mail.ParseAddressList(field.value);if err!=nil{return nil,nil,ErrSMTPConfig}
		var formatted []string
		for _,a:=range list{if strings.ContainsFunc(a.Address,unicode.IsControl){return nil,nil,ErrSMTPConfig};recipients=append(recipients,a.Address);formatted=append(formatted,a.String())}
		if field.name!="Bcc"{headers=append(headers,field.name+": "+strings.Join(formatted,", "))}
	}
	if len(recipients)==0||len(recipients)>50{return nil,nil,ErrSMTPConfig}
	a,err:=mail.ParseAddress(from);if err!=nil||a.Address!=from{return nil,nil,ErrSMTPConfig}
	var msg bytes.Buffer
	fmt.Fprintf(&msg,"From: %s\r\nDate: %s\r\nMessage-ID: <%s@milo.local>\r\nSubject: %s\r\n",a.String(),time.Now().Format(time.RFC1123Z),rand.Text(),mime.QEncoding.Encode("utf-8",d.Subject))
	for _,header:=range headers{fmt.Fprint(&msg,header,"\r\n")}
	fmt.Fprint(&msg,"MIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
	w:=quotedprintable.NewWriter(&msg)
	if _,err:=w.Write([]byte(d.Body));err!=nil{return nil,nil,err}
	if err:=w.Close();err!=nil{return nil,nil,err}
	return recipients,msg.Bytes(),nil
}

func submitSMTP(ctx context.Context,c SMTPSettings,password,from string,to []string,body []byte)error{
	conn,err:=(&net.Dialer{Timeout:10*time.Second}).DialContext(ctx,"tcp",net.JoinHostPort(c.Host,strconv.Itoa(int(c.Port))))
	if err!=nil{return ErrSMTPFailed}
	defer conn.Close()
	stop:=context.AfterFunc(ctx,func(){_ = conn.Close()});defer stop()
	cfg:=&tls.Config{ServerName:c.Host,MinVersion:tls.VersionTLS12}
	var wire net.Conn=conn
	if c.Mode=="tls"{secure:=tls.Client(conn,cfg);if secure.HandshakeContext(ctx)!=nil{return ErrSMTPFailed};wire=secure}
	client,err:=smtp.NewClient(wire,c.Host);if err!=nil{return ErrSMTPFailed};defer client.Close()
	if c.Mode=="starttls"{if err:=client.StartTLS(cfg);err!=nil{return ErrSMTPFailed}}else if c.Mode!="tls"{return ErrSMTPConfig}
	if err:=client.Auth(smtp.PlainAuth("",c.Username,password,c.Host));err!=nil{return ErrSMTPFailed}
	if err:=client.Mail(from);err!=nil{return ErrSMTPFailed}
	for _,recipient:=range to{if err:=client.Rcpt(recipient);err!=nil{return ErrSMTPFailed}}
	data,err:=client.Data();if err!=nil{return ErrSMTPFailed}
	if _,err:=data.Write(body);err!=nil{return ErrSMTPUncertain}
	if err:=data.Close();err!=nil{return ErrSMTPUncertain}
	return nil // final DATA acknowledgement, not QUIT, determines success
}

func (j *accountJobs) sendDraft(current func()(*Store,error))func(context.Context,map[string]string)error{
	return func(ctx context.Context,args map[string]string)error{
		id,job:=args["id"],args["job"]
		version,err:=strconv.ParseInt(args["version"],10,64)
		if len(args)!=3||id==""||len(id)>64||job==""||len(job)>64||err!=nil||version<1{return invalidInput()}
		s,err:=current();if err!=nil{return err}
		return j.start(job,"send","",func(ctx context.Context)(string,error){
			d,err:=s.draft(ctx,id);if err!=nil||d.State!="draft"||d.Version!=version{return "",ErrSMTPConfig}
			c,key,err:=s.smtpSettings(ctx,d.Account);if err!=nil{return "",ErrSMTPConfig}
			if j.credentials==nil{return "",ErrCredentialUnavailable}
			password,err:=j.credentials.Get(ctx,key);if err!=nil||len(password)==0{return "",ErrCredentialUnavailable}
			var from string
			if err:=s.db.QueryRowContext(ctx,"SELECT address FROM accounts WHERE id=?",d.Account).Scan(&from);err!=nil{return "",ErrSMTPConfig}
			to,body,err:=prepareMail(d,from);if err!=nil{return "",err}
			result,err:=s.db.ExecContext(ctx,"UPDATE mail_drafts SET state='sending' WHERE id=? AND version=? AND state='draft'",id,version)
			if err!=nil{return "",err};if n,err:=result.RowsAffected();err!=nil||n!=1{return "",ErrSMTPConfig}
			err=submitSMTP(ctx,c,string(password),from,to,body)
			state:="sent"
			if errors.Is(err,ErrSMTPUncertain){state="uncertain"}else if err!=nil{state="draft"}
			persist,cancel:=context.WithTimeout(context.WithoutCancel(ctx),3*time.Second);defer cancel()
			saved,saveErr:=s.db.ExecContext(persist,"UPDATE mail_drafts SET state=?,updated=?,version=version+1 WHERE id=? AND state='sending'",state,time.Now().Unix(),id)
			if saveErr!=nil{return "",ErrSMTPUncertain}
			if n,saveErr:=saved.RowsAffected();saveErr!=nil||n!=1{return "",ErrSMTPUncertain}
			return "",err
		})
	}
}
