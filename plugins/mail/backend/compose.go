package backend

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/local"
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
	Delivery *submissionReceipt `json:"delivery,omitempty"`
	Response *draftResponse `json:"response,omitempty"`
	attachments []outgoingAttachment
}

type SMTPSettings struct {
	Host string `json:"host"`
	Port uint16 `json:"port"`
	Username string `json:"username"`
	Mode string `json:"mode"`
	OAuth2 bool `json:"-"` // set only by trusted account credential resolution
}

const draftColumns = "id,account_id,recipients,cc,bcc,subject,body,state,updated,version"

func scanDraft(row interface{ Scan(...any) error }) (Draft,error) {
	var d Draft
	err:=row.Scan(&d.ID,&d.Account,&d.To,&d.Cc,&d.Bcc,&d.Subject,&d.Body,&d.State,&d.Updated,&d.Version)
	return d,err
}

func (s *Store) draft(ctx context.Context,id string)(Draft,error) {
	d,err:=scanDraft(s.db.QueryRowContext(ctx,"SELECT "+draftColumns+" FROM mail_drafts WHERE id=?",id))
	if err!=nil{return d,err}
	var receipt submissionReceipt
	err=s.db.QueryRowContext(ctx,`SELECT message_identifier,state,started_at,finished_at,smtp_code
		FROM mail_submissions WHERE draft_id=? ORDER BY draft_version DESC LIMIT 1`,id).
		Scan(&receipt.MessageID,&receipt.State,&receipt.StartedAt,&receipt.FinishedAt,&receipt.Code)
	if err==nil{d.Delivery=&receipt}
	if errors.Is(err,sql.ErrNoRows){err=nil}
	if err!=nil{return d,err}
	d.Response,err=s.readDraftResponse(ctx,id)
	return d,err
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
		result,err=s.db.ExecContext(ctx,`UPDATE mail_drafts SET account_id=?,recipients=?,cc=?,bcc=?,subject=?,body=?,updated=?,version=version+1 WHERE id=? AND version=? AND state='draft'
			AND NOT EXISTS(SELECT 1 FROM draft_responses r WHERE r.draft_id=mail_drafts.id AND r.account_id<>?)`,d.Account,d.To,d.Cc,d.Bcc,d.Subject,d.Body,time.Now().Unix(),d.ID,d.Version,d.Account)
	}
	if err!=nil{return err}
	if n,err:=result.RowsAffected();err!=nil||n!=1{return invalidInput()}
	return nil
}

func (j *accountJobs) draftSave(current func() (*Store, error)) func(context.Context, map[string]string) error {
	return func(ctx context.Context, args map[string]string) error {
		var d Draft
		if err := local.DecodeActionJSON(args, "part", &d); err != nil {
			return invalidInput()
		}
		s, err := current()
		if err != nil {
			return err
		}
		if err := s.saveDraft(ctx, d); err != nil {
			return err
		}
		j.changed()
		return nil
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
			if err:=s.requirePasswordAccount(ctx,account);err!=nil{return "",err}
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
			password,err:=s.smtpSecret(ctx,j.credentials,d.Account,key,&c);if err!=nil{return "",err}
			var from string
			if err:=s.db.QueryRowContext(ctx,"SELECT address FROM accounts WHERE id=?",d.Account).Scan(&from);err!=nil{return "",ErrSMTPConfig}
			messageID:=rand.Text()+"@milo.local"
			d.attachments,err=s.outgoingAttachments(ctx,d.ID)
			if err!=nil{return "",err}
			to,body,err:=prepareSubmission(d,from,messageID,time.Now())
			if err!=nil{return "",err}
			if err:=s.beginSubmission(ctx,d,messageID);err!=nil{return "",err}
			err=submitSMTP(ctx,c,string(password),from,to,body)
			persist,cancel:=context.WithTimeout(context.WithoutCancel(ctx),3*time.Second)
			defer cancel()
			if saveErr:=s.finishSubmission(persist,d,err);saveErr!=nil{return "",ErrSMTPUncertain}
			return "",err
		})
	}
}
