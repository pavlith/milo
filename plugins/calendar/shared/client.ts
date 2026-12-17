import { ownedClient, resourceID, type OwnedTransport } from "@milo-platform/plugin-ui/workspace";
export const owner="pavlith.calendar";
export type Calendar={id:string;name:string;color:string;revision:number};
export type CalendarEvent={id:string;calendarId:string;uid?:string;title:string;description:string;location:string;allDay:boolean;start:number;end:number;timezone:string;revision:number};
export type Cursor={start:number;id:string};
export type EventWindow={calendarId?:string;start:number;end:number;dateStart:number;dateEnd:number;after?:Cursor};
export type EventPage={items:CalendarEvent[];next?:Cursor};
export {resourceID as newID};
export function calendarClient(transport:OwnedTransport,changed?:()=>void){
    const {query,mutate,open}=ownedClient(owner,transport);
    async function save(operation:string,value:object){await mutate(operation,value);changed?.();}
    return {
        calendars:(signal?:AbortSignal)=>query<Calendar[]>("calendars",{},signal),
        events:(window:EventWindow,signal?:AbortSignal)=>query<EventPage>("events",window,signal),
        saveCalendar:(value:Calendar)=>save("calendar-save",value),
        deleteCalendar:({id,revision}:Calendar)=>save("calendar-delete",{id,revision}),
        saveEvent:(value:CalendarEvent)=>save("event-save",value),
        deleteEvent:({id,revision}:CalendarEvent)=>save("event-delete",{id,revision}),
        open:(id="all")=>open("open",id)
    };
}
export type CalendarClient=ReturnType<typeof calendarClient>;
