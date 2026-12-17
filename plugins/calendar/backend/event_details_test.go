package backend

import (
	"testing"
	"github.com/pavlith/milo/sdk/go/local"
)

func TestEventDetailsMigrationAndAtomicSave(t *testing.T){
	ctx:=t.Context()
	dir:=t.TempDir()
	db,err:=local.OpenSQLite(ctx,dir,"calendar.sqlite",schema)
	if err!=nil{t.Fatal(err)}
	if _,err:=db.ExecContext(ctx,"INSERT INTO calendars VALUES('c','local','Test','#123456',1)");err!=nil{t.Fatal(err)}
	if _,err:=db.ExecContext(ctx,`INSERT INTO events VALUES('e','c','e@milo.local','Old','Notes','',0,1767225600,1767229200,'UTC',1,0)`);err!=nil{t.Fatal(err)}
	if err:=db.Close();err!=nil{t.Fatal(err)}
	s,err:=Open(ctx,dir);if err!=nil{t.Fatal(err)}
	defer s.Close()
	ref:=struct{ID string `json:"id"`}{"e"}
	e,err:=s.Event(ctx,ref)
	if err!=nil||e==nil||e.Status!="confirmed"||e.Availability!="busy"||e.Visibility!="default"||len(e.Attendees)!=0{t.Fatalf("migration: %+v %v",e,err)}
	e.Status="tentative";e.Availability="free";e.Visibility="private";e.Organizer="owner@example.test"
	e.Attendees=[]Attendee{{Email:"guest@example.test",Name:"Guest",Role:"optional",Participation:"accepted"}}
	if err:=s.SaveEvent(ctx,*e);err!=nil{t.Fatal(err)}
	e.Attendees=nil
	if err:=s.SaveEvent(ctx,*e);err==nil{t.Fatal("stale edit accepted")}
	e,err=s.Event(ctx,ref)
	if err!=nil||e.Revision!=2||len(e.Attendees)!=1||e.Attendees[0].Participation!="accepted"||e.Status!="tentative"{t.Fatalf("atomic edit: %+v %v",e,err)}
	e.Attendees=append(e.Attendees,Attendee{Email:"GUEST@example.test"})
	if err:=s.SaveEvent(ctx,*e);err==nil{t.Fatal("duplicate attendee accepted")}
	e,err=s.Event(ctx,ref)
	if err!=nil||e.Revision!=2||len(e.Attendees)!=1{t.Fatal("invalid edit mutated event")}
	q:=Window{Start:e.Start,End:e.End,DateStart:1767225600,DateEnd:1767312000}
	page,err:=s.Events(ctx,q)
	if err!=nil||len(page.Items)!=1||len(page.Items[0].Attendees)!=0||page.Items[0].Organizer!=""||page.Items[0].Description!=""||page.Items[0].Status!="tentative"{t.Fatalf("summary: %+v %v",page,err)}
	if err:=s.DeleteEvent(ctx,Ref{ID:e.ID,Revision:e.Revision});err!=nil{t.Fatal(err)}
	var count int
	if err:=s.db.QueryRowContext(ctx,"SELECT COUNT(*) FROM event_attendees").Scan(&count);err!=nil||count!=0{t.Fatal("attendee cascade")}
}
