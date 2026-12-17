package backend

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

func TestSMTPSubmissionOutcomes(t *testing.T) {
	for _,tc:=range []struct{name,mechanism,reply string;rejectRecipient bool;want error;code int}{
		{name:"accepted",mechanism:"PLAIN",reply:"250 queued"},
		{name:"login",mechanism:"LOGIN",reply:"250 queued"},
		{name:"explicit rejection",mechanism:"PLAIN",reply:"554 rejected",want:ErrSMTPRejected,code:554},
		{name:"lost acknowledgement",mechanism:"PLAIN",want:ErrSMTPUncertain},
		{name:"recipient rejected",mechanism:"PLAIN",rejectRecipient:true,want:ErrSMTPFailed,code:550},
	}{
		t.Run(tc.name,func(t *testing.T){
			listener,roots:=fixtureTLS(t)
			done:=make(chan error,1)
			go func(){
				conn,err:=listener.Accept()
				if err!=nil{done<-err;return}
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(5*time.Second))
				wire:=textproto.NewConn(conn)
				defer wire.Close()
				write:=func(line string)error{return wire.PrintfLine("%s",line)}
				expect:=func(prefix string)error{
					line,err:=wire.ReadLine()
					if err!=nil{return err}
					if !strings.HasPrefix(line,prefix){return fmt.Errorf("unexpected command (expected %s)",prefix)}
					return nil
				}
				serve:=func()error{
					if err:=write("220 fixture ESMTP");err!=nil{return err}
					if err:=expect("EHLO ");err!=nil{return err}
					if err:=write("250-fixture");err!=nil{return err}
					if err:=write("250 AUTH "+tc.mechanism);err!=nil{return err}
					if tc.mechanism=="PLAIN"{
						if err:=expect("AUTH PLAIN ");err!=nil{return err}
					}else{
						if err:=expect("AUTH LOGIN");err!=nil{return err}
						if err:=write("334 VXNlcm5hbWU6");err!=nil{return err}
						if err:=expect(base64.StdEncoding.EncodeToString([]byte(fixtureUser)));err!=nil{return err}
						if err:=write("334 UGFzc3dvcmQ6");err!=nil{return err}
						if err:=expect(base64.StdEncoding.EncodeToString([]byte(fixturePassword)));err!=nil{return err}
					}
					if err:=write("235 authenticated");err!=nil{return err}
					if err:=expect("MAIL FROM:<sender@example.invalid>");err!=nil{return err}
					if err:=write("250 sender ok");err!=nil{return err}
					if err:=expect("RCPT TO:<reader@example.invalid>");err!=nil{return err}
					if tc.rejectRecipient{
						if err:=write("550 rejected");err!=nil{return err}
						if _,err:=wire.ReadLine();err==nil{return errors.New("unexpected command after recipient rejection")}
						return nil
					}
					if err:=write("250 recipient ok");err!=nil{return err}
					if err:=expect("DATA");err!=nil{return err}
					if err:=write("354 send message");err!=nil{return err}
					body,err:=wire.ReadDotBytes()
					if err!=nil{return err}
					if !bytes.Contains(body,[]byte("Hello reader")){return errors.New("message missing")}
					if tc.reply!=""{return write(tc.reply)}
					return nil
				}
				done<-serve()
			}()
			ctx,cancel:=context.WithTimeout(t.Context(),8*time.Second)
			defer cancel()
			c:=SMTPSettings{Host:"127.0.0.1",Port:uint16(listener.Addr().(*net.TCPAddr).Port),Username:fixtureUser,Mode:"tls"}
			err:=submitSMTPWithRoots(ctx,c,fixturePassword,"sender@example.invalid",[]string{"reader@example.invalid"},[]byte("Subject: Test\r\n\r\nHello reader\r\n"),roots)
			if !errors.Is(err,tc.want)||smtpStatusCode(err)!=tc.code{t.Fatalf("submission: %v code=%d",err,smtpStatusCode(err))}
			select{
			case err:=<-done:if err!=nil{t.Fatal(err)}
			case <-ctx.Done():t.Fatal("SMTP fixture did not finish")
			}
		})
	}
}

func TestSubmissionJournalRecovery(t *testing.T){
	ctx:=t.Context()
	dir:=t.TempDir()
	s,err:=Open(ctx,dir);if err!=nil{t.Fatal(err)}
	if err:=s.SeedDemo(ctx);err!=nil{t.Fatal(err)}
	d:=Draft{ID:"smtp-journal",Account:demoAccount,To:"a@example.invalid",Subject:"Test",Body:"Hello"}
	if err:=s.saveDraft(ctx,d);err!=nil{t.Fatal(err)}
	d,err=s.draft(ctx,d.ID);if err!=nil{t.Fatal(err)}
	if err:=s.beginSubmission(ctx,d,"first@milo.local");err!=nil{t.Fatal(err)}
	if err:=s.beginSubmission(ctx,d,"duplicate@milo.local");err==nil{t.Fatal("duplicate claim accepted")}
	if err:=s.finishSubmission(ctx,d,&smtpFailure{kind:ErrSMTPRejected,code:554});err!=nil{t.Fatal(err)}
	d,err=s.draft(ctx,d.ID)
	if err!=nil||d.State!="draft"||d.Delivery==nil||d.Delivery.State!="failed"||d.Delivery.Code!=554||d.Version!=2{t.Fatalf("failed receipt: %+v %v",d,err)}
	if err:=s.beginSubmission(ctx,d,"second@milo.local");err!=nil{t.Fatal(err)}
	if err:=s.Close();err!=nil{t.Fatal(err)}
	s,err=Open(ctx,dir);if err!=nil{t.Fatal(err)}
	defer s.Close()
	d,err=s.draft(ctx,d.ID)
	if err!=nil||d.State!="uncertain"||d.Delivery==nil||d.Delivery.State!="uncertain"||d.Delivery.MessageID!="second@milo.local"{t.Fatalf("recovered receipt: %+v %v",d,err)}
	if err:=s.beginSubmission(ctx,d,"third@milo.local");err==nil{t.Fatal("uncertain submission replayed")}
}

func TestSMTPRecipientDedupAndMessageID(t *testing.T){
	d:=Draft{ID:"draft",Account:demoAccount,To:"alice@EXAMPLE.invalid",Cc:"alice@example.invalid",Bcc:"hidden@example.invalid",Subject:strings.Repeat("Привет ",25),Body:"hello"}
	to,body,err:=prepareSubmission(d,"sender@example.invalid","test@milo.local",time.Unix(1,0))
	if err!=nil||len(to)!=2||!bytes.Contains(body,[]byte("Message-ID: <test@milo.local>"))||bytes.Contains(body,[]byte("hidden@example.invalid")){t.Fatalf("envelope: %v %v",to,err)}
	for _,line:=range bytes.Split(body,[]byte("\r\n")){if len(line)>998{t.Fatal("overlong line")}}
}
