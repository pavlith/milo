package backend

import (
	"context"
	"errors"
	"time"
)

const submissionMigration = `CREATE TABLE mail_submissions (
	draft_id TEXT NOT NULL REFERENCES mail_drafts(id) ON DELETE CASCADE,
	draft_version INTEGER NOT NULL,
	message_identifier TEXT NOT NULL UNIQUE,
	state TEXT NOT NULL CHECK(state IN ('sending','accepted','failed','uncertain')),
	started_at INTEGER NOT NULL,
	finished_at INTEGER NOT NULL DEFAULT 0,
	smtp_code INTEGER NOT NULL DEFAULT 0 CHECK(smtp_code=0 OR smtp_code BETWEEN 400 AND 599 OR smtp_code=250),
	PRIMARY KEY(draft_id,draft_version)
);`

type submissionReceipt struct {
	MessageID string `json:"messageId"`
	State string `json:"state"`
	StartedAt int64 `json:"startedAt"`
	FinishedAt int64 `json:"finishedAt,omitempty"`
	Code int `json:"code,omitempty"`
}

// Claim the draft and record its exact outgoing Message-ID before any
// network submission. A process interruption cannot silently retry DATA.
func(s *Store) beginSubmission(ctx context.Context,d Draft,messageID string)error{
	tx,err:=s.db.BeginTx(ctx,nil)
	if err!=nil{return err}
	defer tx.Rollback()
	res,err:=tx.ExecContext(ctx,"UPDATE mail_drafts SET state='sending' WHERE id=? AND version=? AND state='draft' AND NOT EXISTS(SELECT 1 FROM draft_attachments a WHERE a.draft_id=mail_drafts.id AND a.ready=0)",d.ID,d.Version)
	if err!=nil{return err}
	if n,err:=res.RowsAffected();err!=nil||n!=1{return ErrSMTPConfig}
	if _,err:=tx.ExecContext(ctx,`INSERT INTO mail_submissions(draft_id,draft_version,message_identifier,state,started_at)
		VALUES(?,?,?,'sending',?)`,d.ID,d.Version,messageID,time.Now().Unix());err!=nil{return err}
	return tx.Commit()
}

func(s *Store) finishSubmission(ctx context.Context,d Draft,deliveryErr error)error{
	state,receipt,code:="sent","accepted",250
	if deliveryErr!=nil{
		state,receipt,code="draft","failed",smtpStatusCode(deliveryErr)
		if errors.Is(deliveryErr,ErrSMTPUncertain){state,receipt="uncertain","uncertain"}
	}
	tx,err:=s.db.BeginTx(ctx,nil)
	if err!=nil{return err}
	defer tx.Rollback()
	now:=time.Now().Unix()
	res,err:=tx.ExecContext(ctx,`UPDATE mail_submissions SET state=?,finished_at=?,smtp_code=?
		WHERE draft_id=? AND draft_version=? AND state='sending'`,receipt,now,code,d.ID,d.Version)
	if err!=nil{return err}
	if n,err:=res.RowsAffected();err!=nil||n!=1{return ErrSMTPUncertain}
	res,err=tx.ExecContext(ctx,`UPDATE mail_drafts SET state=?,updated=?,version=version+1
		WHERE id=? AND version=? AND state='sending'`,state,now,d.ID,d.Version)
	if err!=nil{return err}
	if n,err:=res.RowsAffected();err!=nil||n!=1{return ErrSMTPUncertain}
	return tx.Commit()
}
