package backend
import (
	"fmt"
	"testing"
	"time"
)
func TestCalendarLifecycle(t *testing.T){
	ctx:=t.Context()
	dir:=t.TempDir()
	s,err:=Open(ctx,dir);if err!=nil{t.Fatal(err)}
	c:=Calendar{ID:"personal",Name:"Personal",Color:"#2563eb"}
	if err:=s.SaveCalendar(ctx,c);err!=nil{t.Fatal(err)}
	if err:=s.SaveCalendar(ctx,c);err==nil{t.Fatal("duplicate create")}
	e:=Event{ID:"event",CalendarID:c.ID,Title:"Meeting",Start:1767225600,End:1767229200,Timezone:"Europe/Amsterdam"}
	if err:=s.SaveEvent(ctx,e);err!=nil{t.Fatal(err)}
	if err:=s.DeleteCalendar(ctx,Ref{ID:c.ID,Revision:1});err==nil{t.Fatal("nonempty deletion")}
	e.Revision=1;e.Title="Changed"
	if err:=s.SaveEvent(ctx,e);err!=nil{t.Fatal(err)}
	if err:=s.SaveEvent(ctx,e);err==nil{t.Fatal("stale edit")}
	if err:=s.Close();err!=nil{t.Fatal(err)}
	s,err=Open(ctx,dir);if err!=nil{t.Fatal(err)}
	defer s.Close()
	got,err:=s.Event(ctx,struct{ID string `json:"id"`}{e.ID})
	if err!=nil||got==nil||got.Title!="Changed"||got.Revision!=2||got.UID!="event@milo.local"{t.Fatalf("reopen: %+v %v",got,err)}
	if err:=s.DeleteEvent(ctx,Ref{ID:e.ID,Revision:1});err==nil{t.Fatal("stale delete")}
	if err:=s.DeleteEvent(ctx,Ref{ID:e.ID,Revision:2});err!=nil{t.Fatal(err)}
	if err:=s.DeleteCalendar(ctx,Ref{ID:c.ID,Revision:1});err!=nil{t.Fatal(err)}
}
func TestCalendarWindowAndCivilDates(t *testing.T){
	ctx:=t.Context()
	s,err:=Open(ctx,t.TempDir());if err!=nil{t.Fatal(err)}
	defer s.Close()
	if err:=s.SaveCalendar(ctx,Calendar{ID:"c",Name:"Test",Color:"#123456"});err!=nil{t.Fatal(err)}
	date:=time.Date(2026,3,29,0,0,0,0,time.UTC).Unix()
	loc,err:=time.LoadLocation("Europe/Amsterdam");if err!=nil{t.Fatal(err)}
	start:=time.Date(2026,3,29,0,0,0,0,loc).Unix()
	end:=time.Date(2026,3,30,0,0,0,0,loc).Unix()
	for i:=range 23{
		e:=Event{ID:fmt.Sprintf("a%02d",i),CalendarID:"c",Title:"All day",AllDay:true,Start:date,End:date+86400}
		if err:=s.SaveEvent(ctx,e);err!=nil{t.Fatal(err)}
	}
	for _,e:=range []Event{
		{ID:"overlap",CalendarID:"c",Title:"Overlap",Start:start-3600,End:start+60,Timezone:loc.String()},
		{ID:"excluded",CalendarID:"c",Title:"Excluded",Start:end,End:end+60,Timezone:loc.String()},
	}{if err:=s.SaveEvent(ctx,e);err!=nil{t.Fatal(err)}}
	q:=Window{Start:start,End:end,DateStart:date,DateEnd:date+86400}
	one,err:=s.Events(ctx,q)
	if err!=nil||len(one.Items)!=20||one.Next==nil||one.Items[0].ID!="overlap"{t.Fatalf("page 1: %+v %v",one,err)}
	q.After=one.Next
	two,err:=s.Events(ctx,q)
	if err!=nil||len(two.Items)!=4||two.Next!=nil{t.Fatalf("page 2: %+v %v",two,err)}
	if err:=s.SaveEvent(ctx,Event{ID:"bad",CalendarID:"c",Title:"Invalid",AllDay:true,Start:date+1,End:date+86400});err==nil{t.Fatal("non-midnight civil date")}
	if err:=s.SaveEvent(ctx,Event{ID:"bad",CalendarID:"missing",Title:"Invalid",Start:start,End:end,Timezone:"UTC"});err==nil{t.Fatal("missing calendar")}
}
