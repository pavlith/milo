# Milo Calendar

Native local-first calendar plugin. C01/C02 establish a private SQLite store and
lifecycle-scoped SDK backend. The schema separates sources, calendars and events,
inspired by Aerion's calendar architecture (reference:
https://github.com/hkdb/aerion/tree/7f50a6260905c31099033bdaad01d1e74456d895/extensions/calendar/backend).
No Aerion source code or runtime is imported.

Timed events store UTC instants and their IANA timezone; all-day events store
civil dates as UTC midnight with an exclusive end. Query windows separate the
two time models. Local IDs and iCalendar UIDs are stable; revisions protect
against stale writes and deletes. Empty calendar deletion only. Event pages
are bounded. No remote providers, recurrence, attendee scheduling or invitation
sending yet.

Roadmap: C03 attendees and event editor, C04 ICS, C05 recurrence, C06 calendar
views, C07 CalDAV, C08 Google, C09 Microsoft, C10 Mail invitations and RSVP,
C11 Contacts, C12 Notify, C13 Universal Resources, C14 global search and AI,
C15 desktop/Android validation.

C01 desktop manifest, PrimarySidebar, Agenda and basic local event editor share the same SDK client with the bundled Android destination. The initial agenda shows seven civil days, with explicit pagination. Timed event input uses the device timezone; nonexistent DST wall times are rejected, and ambiguous fall-back times use the browser's default choice. Rich timezone editing, attendees, recurrence and calendar grid views are future steps. Build with `task calendar:package`, verify with `task calendar:verify`, cross-compile with `task calendar:android-check`.

C03: schema v2 adds status, availability, visibility, organizer and normalized event_attendees. A full event edit and participant replacement share one transaction and revision. Agenda queries omit descriptions, organizers and attendee lists; fetch the event detail before editing. Participants are local metadata only (maximum 12); no invitation or RSVP is transmitted by saving.

C03 shared editor: full event details are loaded before editing; organizer, availability, status, visibility and participant roles are editable on desktop and Android. Contact search uses the existing contacts.recipients capability with manual address entry as fallback; no second address book. Unchanged timed values retain original instants and timezone. The SDK's 8 KiB action envelope also bounds the total event payload.
