package backend
import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	_ "time/tzdata"

	"github.com/pavlith/milo/sdk/go/local"
	_ "modernc.org/sqlite"
)
const ID="pavlith.calendar"
const schema=`
CREATE TABLE calendar_sources (
 id TEXT PRIMARY KEY NOT NULL,
 provider TEXT NOT NULL CHECK(provider='local')
);
INSERT INTO calendar_sources VALUES('local','local');
CREATE TABLE calendars (
 id TEXT PRIMARY KEY NOT NULL,
 source_id TEXT NOT NULL REFERENCES calendar_sources(id),
 name TEXT NOT NULL,
 color TEXT NOT NULL,
 revision INTEGER NOT NULL CHECK(revision>=1)
);
CREATE TABLE events (
 id TEXT PRIMARY KEY NOT NULL,
 calendar_id TEXT NOT NULL REFERENCES calendars(id) ON DELETE CASCADE,
 uid TEXT NOT NULL,
 title TEXT NOT NULL,
 description TEXT NOT NULL,
 location TEXT NOT NULL,
 all_day INTEGER NOT NULL CHECK(all_day IN (0,1)),
 start_at INTEGER NOT NULL,
 end_at INTEGER NOT NULL CHECK(end_at>start_at),
 timezone TEXT NOT NULL,
 revision INTEGER NOT NULL CHECK(revision>=1),
 updated_at INTEGER NOT NULL,
 UNIQUE(calendar_id,uid),
 CHECK((all_day=1 AND timezone='' AND start_at%86400=0 AND end_at%86400=0) OR (all_day=0 AND timezone<>''))
);
CREATE INDEX events_window ON events(all_day,start_at,id);
CREATE INDEX events_calendar_window ON events(calendar_id,all_day,start_at,id);
`
type Store struct{db *sql.DB}
func Open(ctx context.Context,dir string)(*Store,error){
	db,err:=local.OpenSQLite(ctx,dir,"calendar.sqlite",schema, eventDetailsMigration)
	if err!=nil{return nil,err}
	return &Store{db:db},nil
}
func(s *Store)Close()error{return s.db.Close()}
type Calendar struct{
	ID string `json:"id"`
	Name string `json:"name"`
	Color string `json:"color"`
	Revision int64 `json:"revision"`
}
type Event struct{
	ID string `json:"id"`
	CalendarID string `json:"calendarId"`
	UID string `json:"uid,omitempty"`
	Title string `json:"title"`
	Description string `json:"description"`
	Location string `json:"location"`
	AllDay bool `json:"allDay"`
	Start int64 `json:"start"`
	End int64 `json:"end"`
	Timezone string `json:"timezone"`
	Status string `json:"status"`
	Availability string `json:"availability"`
	Visibility string `json:"visibility"`
	Organizer string `json:"organizer,omitempty"`
	Attendees []Attendee `json:"attendees,omitempty"`
	Revision int64 `json:"revision"`
}
type Ref struct{
	ID string `json:"id"`
	Revision int64 `json:"revision"`
}
var idPattern=regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")
var colorPattern=regexp.MustCompile("^#[0-9a-fA-F]{6}$")
func validText(v string,max int,multiline bool)bool{
	return len(v)<=max&&utf8.ValidString(v)&&!strings.ContainsFunc(v,func(r rune)bool{return unicode.IsControl(r)&&!(multiline&&(r=='\n'||r=='\t'))})
}
func requireOne(result sql.Result,err error)error{
	if err!=nil{return err}
	count,err:=result.RowsAffected()
	if err!=nil{return err}
	if count!=1{return local.Unavailable()}
	return nil
}
func(s *Store)Calendars(ctx context.Context,_ struct{})([]Calendar,error){
	rows,err:=s.db.QueryContext(ctx,"SELECT id,name,color,revision FROM calendars ORDER BY name,id")
	if err!=nil{return nil,err}
	defer rows.Close()
	result:=[]Calendar{}
	for rows.Next(){
		var c Calendar
		if err:=rows.Scan(&c.ID,&c.Name,&c.Color,&c.Revision);err!=nil{return nil,err}
		result=append(result,c)
	}
	return result,rows.Err()
}
func(s *Store)SaveCalendar(ctx context.Context,c Calendar)error{
	c.Name=strings.TrimSpace(c.Name)
	if !idPattern.MatchString(c.ID)||c.Name==""||!validText(c.Name,160,false)||!colorPattern.MatchString(c.Color)||c.Revision<0{return local.Invalid()}
	if c.Revision==0{
		return requireOne(s.db.ExecContext(ctx,`INSERT INTO calendars(id,source_id,name,color,revision) SELECT ?,'local',?,?,1 WHERE (SELECT COUNT(*) FROM calendars)<64 ON CONFLICT(id) DO NOTHING`,c.ID,c.Name,c.Color))
	}
	return requireOne(s.db.ExecContext(ctx,"UPDATE calendars SET name=?,color=?,revision=revision+1 WHERE id=? AND revision=?",c.Name,c.Color,c.ID,c.Revision))
}
// Empty calendar deletion only.
func(s *Store)DeleteCalendar(ctx context.Context,r Ref)error{
	if !idPattern.MatchString(r.ID)||r.Revision<1{return local.Invalid()}
	return requireOne(s.db.ExecContext(ctx,`DELETE FROM calendars WHERE id=? AND revision=? AND NOT EXISTS(SELECT 1 FROM events WHERE calendar_id=calendars.id)`,r.ID,r.Revision))
}
const minTime int64=-2208988800
const maxTime int64=7258118400
func validEvent(e Event)bool{
	if !idPattern.MatchString(e.ID)||!idPattern.MatchString(e.CalendarID)||e.Revision<0||strings.TrimSpace(e.Title)==""||
		!validText(e.Title,240,false)||!validText(e.Description,2000,true)||!validText(e.Location,240,false)||
		e.Start<minTime||e.End>maxTime||e.End<=e.Start{return false}
	if e.AllDay{return e.Timezone==""&&e.Start%86400==0&&e.End%86400==0}
	if e.Timezone==""||e.Timezone=="Local"||!validText(e.Timezone,128,false){return false}
	_,err:=time.LoadLocation(e.Timezone)
	return err==nil
}
func(s *Store)SaveEvent(ctx context.Context,e Event)error{
	e.Title=strings.TrimSpace(e.Title)
	if !validEvent(e)||!normalizeEventDetails(&e){return local.Invalid()}
	now:=time.Now().Unix()
	return local.Transaction(ctx,s.db,func(tx *sql.Tx)error{
		var err error
		if e.Revision==0{
			err=requireOne(tx.ExecContext(ctx,`INSERT INTO events(id,calendar_id,uid,title,description,location,all_day,start_at,end_at,timezone,revision,updated_at,status,availability,visibility,organizer)
				SELECT ?,id,?,?,?,?,?,?,?,?,1,?,?,?,?,? FROM calendars WHERE id=? ON CONFLICT(id) DO NOTHING`,
				e.ID,e.ID+"@milo.local",e.Title,e.Description,e.Location,e.AllDay,e.Start,e.End,e.Timezone,now,e.Status,e.Availability,e.Visibility,e.Organizer,e.CalendarID))
		}else{
			err=requireOne(tx.ExecContext(ctx,`UPDATE events SET calendar_id=?,title=?,description=?,location=?,all_day=?,start_at=?,end_at=?,timezone=?,revision=revision+1,updated_at=?,status=?,availability=?,visibility=?,organizer=?
				WHERE id=? AND revision=? AND EXISTS(SELECT 1 FROM calendars WHERE id=?)`,
				e.CalendarID,e.Title,e.Description,e.Location,e.AllDay,e.Start,e.End,e.Timezone,now,e.Status,e.Availability,e.Visibility,e.Organizer,e.ID,e.Revision,e.CalendarID))
		}
		if err!=nil{return err}
		if _,err:=tx.ExecContext(ctx,"DELETE FROM event_attendees WHERE event_id=?",e.ID);err!=nil{return err}
		for i,person:=range e.Attendees{
			if _,err:=tx.ExecContext(ctx,`INSERT INTO event_attendees(event_id,email_key,email,name,role,participation,position) VALUES(?,?,?,?,?,?,?)`,
				e.ID,strings.ToLower(person.Email),person.Email,person.Name,person.Role,person.Participation,i);err!=nil{return err}
		}
		return nil
	})
}
func(s *Store)DeleteEvent(ctx context.Context,r Ref)error{
	if !idPattern.MatchString(r.ID)||r.Revision<1{return local.Invalid()}
	return requireOne(s.db.ExecContext(ctx,"DELETE FROM events WHERE id=? AND revision=?",r.ID,r.Revision))
}
type scanner interface{Scan(...any)error}
const eventColumns="id,calendar_id,uid,title,description,location,all_day,start_at,end_at,timezone,revision,status,availability,visibility,organizer"
const eventSummaryColumns="id,calendar_id,uid,title,'',location,all_day,start_at,end_at,timezone,revision,status,availability,visibility,''"
func scanEvent(row scanner)(Event,error){
	var e Event
	err:=row.Scan(&e.ID,&e.CalendarID,&e.UID,&e.Title,&e.Description,&e.Location,&e.AllDay,&e.Start,&e.End,&e.Timezone,&e.Revision,&e.Status,&e.Availability,&e.Visibility,&e.Organizer)
	return e,err
}
func(s *Store)Event(ctx context.Context,r struct{ID string `json:"id"`})(*Event,error){
	if !idPattern.MatchString(r.ID){return nil,local.Invalid()}
	var result *Event
	err:=local.Transaction(ctx,s.db,func(tx *sql.Tx)error{
		e,err:=scanEvent(tx.QueryRowContext(ctx,"SELECT "+eventColumns+" FROM events WHERE id=?",r.ID))
		if errors.Is(err,sql.ErrNoRows){return nil}
		if err!=nil{return err}
		e.Attendees=[]Attendee{}
		rows,err:=tx.QueryContext(ctx,"SELECT email,name,role,participation FROM event_attendees WHERE event_id=? ORDER BY position",r.ID)
		if err!=nil{return err}
		defer rows.Close()
		for rows.Next(){
			var a Attendee
			if err:=rows.Scan(&a.Email,&a.Name,&a.Role,&a.Participation);err!=nil{return err}
			e.Attendees=append(e.Attendees,a)
		}
		if err:=rows.Err();err!=nil{return err}
		result=&e
		return nil
	})
	return result,err
}
// Separate UTC instant and civil-date windows. End is exclusive.
type Window struct{
	CalendarID string `json:"calendarId,omitempty"`
	Start int64 `json:"start"`
	End int64 `json:"end"`
	DateStart int64 `json:"dateStart"`
	DateEnd int64 `json:"dateEnd"`
	After *Cursor `json:"after,omitempty"`
}
type Cursor struct{
	Start int64 `json:"start"`
	ID string `json:"id"`
}
type EventPage struct{
	Items []Event `json:"items"`
	Next *Cursor `json:"next,omitempty"`
}
const eventPageSize=20
func(s *Store)Events(ctx context.Context,q Window)(EventPage,error){
	page:=EventPage{Items:[]Event{}}
	if q.Start<minTime||q.End>maxTime||q.End<=q.Start||q.End-q.Start>367*86400||
		q.DateStart<minTime||q.DateEnd>maxTime||q.DateEnd<=q.DateStart||q.DateEnd-q.DateStart>366*86400||
		q.DateStart%86400!=0||q.DateEnd%86400!=0||q.CalendarID!=""&&!idPattern.MatchString(q.CalendarID)||
		q.After!=nil&&(!idPattern.MatchString(q.After.ID)||q.After.Start<minTime||q.After.Start>maxTime){return page,local.Invalid()}
	query:="SELECT "+eventSummaryColumns+` FROM events WHERE ((all_day=0 AND start_at<? AND end_at>?) OR (all_day=1 AND start_at<? AND end_at>?))`
	args:=[]any{q.End,q.Start,q.DateEnd,q.DateStart}
	if q.CalendarID!=""{query+=" AND calendar_id=?";args=append(args,q.CalendarID)}
	if q.After!=nil{query+=" AND (start_at,id)>(?,?)";args=append(args,q.After.Start,q.After.ID)}
	query+=" ORDER BY start_at,id LIMIT ?"
	args=append(args,eventPageSize+1)
	rows,err:=s.db.QueryContext(ctx,query,args...)
	if err!=nil{return page,err}
	defer rows.Close()
	for rows.Next(){
		e,err:=scanEvent(rows);if err!=nil{return page,err}
		if len(page.Items)==eventPageSize{
			last:=page.Items[len(page.Items)-1]
			page.Next=&Cursor{Start:last.Start,ID:last.ID}
			break
		}
		page.Items=append(page.Items,e)
	}
	return page,rows.Err()
}
