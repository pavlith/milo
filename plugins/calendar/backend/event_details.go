package backend

import (
	"encoding/json"
	"net/mail"
	"strings"
	"unicode"
)

const eventDetailsMigration = `
ALTER TABLE events ADD COLUMN status TEXT NOT NULL DEFAULT 'confirmed' CHECK(status IN ('confirmed','tentative','cancelled'));
ALTER TABLE events ADD COLUMN availability TEXT NOT NULL DEFAULT 'busy' CHECK(availability IN ('busy','free'));
ALTER TABLE events ADD COLUMN visibility TEXT NOT NULL DEFAULT 'default' CHECK(visibility IN ('default','public','private','confidential'));
ALTER TABLE events ADD COLUMN organizer TEXT NOT NULL DEFAULT '';
CREATE TABLE event_attendees (
 event_id TEXT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
 email_key TEXT NOT NULL,
 email TEXT NOT NULL,
 name TEXT NOT NULL,
 role TEXT NOT NULL CHECK(role IN ('required','optional','non-participant','chair')),
 participation TEXT NOT NULL CHECK(participation IN ('needs-action','accepted','declined','tentative','delegated')),
 position INTEGER NOT NULL,
 PRIMARY KEY(event_id,email_key),
 UNIQUE(event_id,position)
);
`

const maxAttendees=12

type Attendee struct {
	Email string `json:"email"`
	Name string `json:"name"`
	Role string `json:"role"`
	Participation string `json:"participation"`
}

func validMailbox(value string)bool{
	if len(value)>254||value==""||strings.ContainsFunc(value,func(r rune)bool{return unicode.IsControl(r)||unicode.IsSpace(r)}){return false}
	a,err:=mail.ParseAddress(value)
	return err==nil&&a.Name==""&&a.Address==value&&strings.Contains(value,"@")
}

func oneOf(value string,allowed ...string)bool{
	for _,item:=range allowed{if value==item{return true}}
	return false
}

// Only local metadata. Saving never sends invitations or changes any
// remote participation state. Normalize default values for old events.
func normalizeEventDetails(e *Event)bool{
	if e.Status==""{e.Status="confirmed"}
	if e.Availability==""{e.Availability="busy"}
	if e.Visibility==""{e.Visibility="default"}
	e.Organizer=strings.TrimSpace(e.Organizer)
	if !oneOf(e.Status,"confirmed","tentative","cancelled")||
		!oneOf(e.Availability,"busy","free")||
		!oneOf(e.Visibility,"default","public","private","confidential")||
		(e.Organizer!=""&&!validMailbox(e.Organizer))||len(e.Attendees)>maxAttendees{return false}
	seen:=map[string]bool{}
	for i:=range e.Attendees{
		a:=&e.Attendees[i]
		a.Email=strings.TrimSpace(a.Email)
		a.Name=strings.TrimSpace(a.Name)
		if a.Role==""{a.Role="required"}
		if a.Participation==""{a.Participation="needs-action"}
		key:=strings.ToLower(a.Email)
		if !validMailbox(a.Email)||!validText(a.Name,80,false)||seen[key]||
			!oneOf(a.Role,"required","optional","non-participant","chair")||
			!oneOf(a.Participation,"needs-action","accepted","declined","tentative","delegated"){return false}
		seen[key]=true
	}
	// The SDK action envelope permits at most 8 KiB. Bound the complete
	// encoded object as well, including escaped characters.
	raw,err:=json.Marshal(e)
	return err==nil&&len(raw)<=8192
}
