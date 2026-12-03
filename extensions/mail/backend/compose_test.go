package backend

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestDraftPersistenceAndCompareSwap(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := Open(ctx, dir)
	if err != nil { t.Fatal(err) }
	if err := s.SeedDemo(ctx); err != nil { t.Fatal(err) }
	d := Draft{ID:"first", Account:demoAccount, To:"test@example.invalid", Subject:"Subject", Body:"Hello"}
	if err := s.saveDraft(ctx,d); err != nil { t.Fatal(err) }
	if err := s.saveDraft(ctx,d); err == nil { t.Fatal("duplicate creation accepted") }
	d,err=s.draft(ctx,d.ID)
	if err!=nil || d.Version!=1 || d.State!="draft" { t.Fatalf("draft: %+v %v",d,err) }
	d.Body="New body"
	if err:=s.saveDraft(ctx,d);err!=nil { t.Fatal(err) }
	if err:=s.saveDraft(ctx,d);err==nil { t.Fatal("stale draft accepted") }
	if _,err:=s.db.ExecContext(ctx,"UPDATE mail_drafts SET state='sending' WHERE id=?",d.ID);err!=nil { t.Fatal(err) }
	if err:=s.Close();err!=nil { t.Fatal(err) }
	s,err=Open(ctx,dir);if err!=nil { t.Fatal(err) }
	defer s.Close()
	d,err=s.draft(ctx,d.ID)
	if err!=nil||d.Body!="New body"||d.State!="uncertain" {t.Fatalf("recovered: %+v %v",d,err)}
	if err:=s.saveDraft(ctx,d);err==nil {t.Fatal("uncertain draft editable")}
	list,err:=s.drafts(ctx,"")
	if err!=nil||len(list)!=1||list[0].Body!=""||list[0].State!="uncertain" {t.Fatalf("list: %+v %v",list,err)}
}

func TestSMTPMessageHeadersAndEnvelope(t *testing.T) {
	d:=Draft{ID:"first", Account:demoAccount, To:"alice@example.invalid", Cc:"copy@example.invalid", Bcc:"secret@example.invalid", Subject:"Привет", Body:"Текст"}
	recipients,body,err:=prepareMail(d,"sender@example.invalid")
	if err!=nil||len(recipients)!=3||recipients[2]!="secret@example.invalid" {t.Fatalf("envelope: %v %v",recipients,err)}
	if bytes.Contains(body,[]byte("secret@example.invalid")) || bytes.Contains(body,[]byte("\r\nBcc:")) {t.Fatal("BCC leaked into message")}
	if !bytes.Contains(body,[]byte("Content-Transfer-Encoding: quoted-printable")) {t.Fatal("missing MIME encoding")}
	d.Subject="x\r\nBcc: injected@example.invalid"
	if _,_,err:=prepareMail(d,"sender@example.invalid");!errors.Is(err,ErrSMTPConfig){t.Fatalf("injection accepted: %v",err)}
	d.Subject="Subject";d.Body=strings.Repeat("я",2501)
	if validDraft(d){t.Fatal("oversized UTF-8 body accepted")}
}
