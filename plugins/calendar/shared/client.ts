import { ownedClient, resourceID, type OwnedTransport } from "@milo-platform/plugin-ui/workspace";
export const owner="pavlith.calendar";
export type Calendar={id:string;name:string;color:string;revision:number};
export type EventStatus="confirmed"|"tentative"|"cancelled";
export type Availability="busy"|"free";
export type Visibility="default"|"public"|"private"|"confidential";
export type AttendeeRole="required"|"optional"|"non-participant"|"chair";
export type Participation="needs-action"|"accepted"|"declined"|"tentative"|"delegated";
export type Attendee={email:string;name:string;role:AttendeeRole;participation:Participation};
export type ContactRecipient={id:string;name:string;email:string};
const contacts={id:"contacts.recipients",version:1};
export type CalendarEvent={id:string;calendarId:string;uid?:string;title:string;description:string;location:string;allDay:boolean;start:number;end:number;timezone:string;revision:number;status:EventStatus;availability:Availability;visibility:Visibility;organizer?:string;attendees?:Attendee[]};
export type Cursor={start:number;id:string};
export type EventWindow={calendarId?:string;start:number;end:number;dateStart:number;dateEnd:number;after?:Cursor};
export type EventPage={items:CalendarEvent[];next?:Cursor};
export {resourceID as newID};
export function calendarClient(transport:OwnedTransport,changed?:()=>void){
    const {query,mutate,open}=ownedClient(owner,transport);
    async function save(operation:string,value:object){await mutate(operation,value);changed?.();}
    return {
        contactSearch:transport.integrations ? {
            available:()=>transport.integrations!.available(contacts,"search"),
            search:(search:string,signal:AbortSignal)=>transport.integrations!.call<ContactRecipient[]>(contacts,"search",{search},signal)
        }:undefined,
        event:(id:string,signal?:AbortSignal)=>query<CalendarEvent|null>("event",{id},signal),
        calendars:(signal?:AbortSignal)=>query<Calendar[]>("calendars",{},signal),
        events:(window:EventWindow,signal?:AbortSignal)=>query<EventPage>("events",window,signal),
        saveCalendar:(value:Calendar)=>save("calendar-save",value),
        deleteCalendar:({id,revision}:Calendar)=>save("calendar-delete",{id,revision}),
        saveEvent:(value:CalendarEvent)=>save("event-save",value),
        deleteEvent:({id,revision}:Pick<CalendarEvent,"id"|"revision">)=>save("event-delete",{id,revision}),
        open:(id="all")=>open("open",id)
    };
}
export type CalendarClient=ReturnType<typeof calendarClient>;
