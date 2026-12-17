<script lang="ts">
    import { untrack, onDestroy } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Select } from "@milo-platform/ui/select";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { translator, type Locale } from "./i18n";
    import { newID,type CalendarClient,type Calendar,type CalendarEvent,type Cursor,type EventStatus,type Availability,type Visibility,type Attendee } from "./client";
    import AttendeesEditor from "./attendees-editor.svelte";
    import { dateInput,dateTimeInput,localDay,parseDate,shiftDay,weekWindow } from "./dates";
    let {client,locale,resource="all"}:{client:CalendarClient;locale:Locale;resource?:string}=$props();
    let t=$derived(translator(locale));
    let date=$state.raw(localDay(new Date()));
    let selected=$state(untrack(()=>resource));
    let calendars=$state.raw<Calendar[]>([]);
    let items=$state.raw<CalendarEvent[]>([]);
    let cursor=$state.raw<Cursor>();
    let loading=$state(false),failed=$state(false),saving=$state(false),saveFailed=$state(false);
    let reload=$state(0),creating=$state(false),editing=$state(false),deleting=$state(false);
    let calendarName=$state(""), calendarColor=$state("#2563eb");
    let eventID=$state(""),revision=$state(0),calendarID=$state(""),title=$state(""),location=$state(""),description=$state("");
    let allDay=$state(false),start=$state(""),end=$state("");
    let status=$state<EventStatus>("confirmed"),availability=$state<Availability>("busy"),visibility=$state<Visibility>("default");
    let organizer=$state(""),attendees=$state<Attendee[]>([]);
    let detailLoading=$state(false);
    let detailRequest:AbortController|undefined;
    let original:CalendarEvent|undefined;
    let originalStart="",originalEnd="";
    onDestroy(()=>detailRequest?.abort());
    let request:AbortController|undefined;
    let alive=true;
    $effect(()=>{const value=resource;untrack(()=>selected=value);});
    $effect(()=>{
        const transport=client,window=weekWindow(date),filter=selected;
        void reload;
        request?.abort();
        const active=new AbortController();request=active;
        loading=true;failed=false;items=[];cursor=undefined;
        void Promise.all([transport.calendars(active.signal),transport.events({...window,...(filter==="all"?{}:{calendarId:filter})},active.signal)]).then(([list,page])=>{
            if(active.signal.aborted)return;
            calendars=list;items=page.items;cursor=page.next;
        }).catch(()=>{if(!active.signal.aborted)failed=true;}).finally(()=>{if(!active.signal.aborted)loading=false;});
        return ()=>active.abort();
    });
    $effect(()=>()=>{alive=false;request?.abort();});
    async function more(){
        if(!cursor||loading||!request)return;
        const active=request;loading=true;failed=false;
        try{
            const page=await client.events({...weekWindow(date),...(selected==="all"?{}:{calendarId:selected}),after:cursor},active.signal);
            if(!active.signal.aborted){items=[...items,...page.items.filter(e=>!items.some(old=>old.id===e.id))];cursor=page.next;}
        }catch{if(!active.signal.aborted)failed=true;}
        finally{if(!active.signal.aborted)loading=false;}
    }
    async function createCalendar(e:SubmitEvent){
        e.preventDefault();if(saving||!calendarName.trim())return;
        saving=true;saveFailed=false;
        try{await client.saveCalendar({id:newID(),name:calendarName,color:calendarColor,revision:0});
            if(alive){calendarName="";creating=false;reload++;}
        }catch{if(alive)saveFailed=true;}
        finally{if(alive)saving=false;}
    }
    async function openEvent(item:CalendarEvent){
        if(saving||detailLoading||editing)return;
        detailRequest?.abort();
        const active=new AbortController();detailRequest=active;
        detailLoading=true;saveFailed=false;
        try{
            const result=await client.event(item.id,active.signal);
            if(!active.signal.aborted){
                if(!result){saveFailed=true;return;}
                edit(result);
            }
        }catch{if(!active.signal.aborted)saveFailed=true;}
        finally{if(!active.signal.aborted)detailLoading=false;}
    }
    function edit(value?:CalendarEvent){
        deleting=false;saveFailed=false;editing=true;
        original=value;
        status=value?.status??"confirmed";availability=value?.availability??"busy";visibility=value?.visibility??"default";
        organizer=value?.organizer??"";attendees=(value?.attendees??[]).map(a=>({...a}));
        const from=new Date(date);from.setHours(9,0,0,0);
        const to=new Date(from.getTime()+3600000);
        eventID=value?.id??newID();revision=value?.revision??0;
        calendarID=value?.calendarId??(calendars.find(c=>c.id===selected)?.id??calendars[0]?.id??"");
        title=value?.title??"";location=value?.location??"";description=value?.description??"";allDay=value?.allDay??false;
        const a=value?new Date(value.start*1000):from,b=value?new Date(value.end*1000):to;
        start=allDay?a.toISOString().slice(0,10):dateTimeInput(a);
        end=allDay?b.toISOString().slice(0,10):dateTimeInput(b);
        originalStart=start;originalEnd=end;
    }
    function toggleDay(){
        allDay=!allDay;
        if(allDay){start=dateInput(date);end=dateInput(shiftDay(date,1));}
        else {start=dateInput(date)+"T09:00";end=dateInput(date)+"T10:00";}
    }
    async function save(e:SubmitEvent){
        e.preventDefault();if(saving)return;
        // Preserve the original instants (including a fall-back DST fold
        // and sub-minute precision) on metadata-only edits.
        const sameKind=original?.allDay===allDay;
        const unchangedStart=sameKind&&start===originalStart;
        const unchangedEnd=sameKind&&end===originalEnd;
        const value:CalendarEvent={id:eventID,calendarId:calendarID,title,location,description,allDay,
            start:unchangedStart?original!.start:parseDate(start,allDay),
            end:unchangedEnd?original!.end:parseDate(end,allDay),
            timezone:allDay?"":unchangedStart&&unchangedEnd?original!.timezone:Intl.DateTimeFormat().resolvedOptions().timeZone||"UTC",
            revision,status,availability,visibility,organizer,attendees:$state.snapshot(attendees)};
        if(!Number.isFinite(value.start)||!Number.isFinite(value.end)||value.end<=value.start){saveFailed=true;return;}
        saving=true;saveFailed=false;
        try{await client.saveEvent(value);if(alive){editing=false;reload++;}}
        catch{if(alive)saveFailed=true;}
        finally{if(alive)saving=false;}
    }
    async function remove(){
        if(!revision||!deleting||saving)return;
        saving=true;saveFailed=false;
        try{await client.deleteEvent({id:eventID,revision});if(alive){editing=false;deleting=false;reload++;}}
        catch{if(alive)saveFailed=true;}
        finally{if(alive)saving=false;}
    }
    function format(e:CalendarEvent){
        const f=new Intl.DateTimeFormat(locale,e.allDay?{dateStyle:"medium",timeZone:"UTC"}:{dateStyle:"medium",timeStyle:"short"});
        return f.format(e.start*1000)+" – "+f.format((e.end-(e.allDay?86400:0))*1000);
    }
    let period=$derived(new Intl.DateTimeFormat(locale,{dateStyle:"medium"}).format(date)+" – "+new Intl.DateTimeFormat(locale,{dateStyle:"medium"}).format(shiftDay(date,6)));
</script>
<div class="calendar-surface milo-form">
    <header class="calendar-row">
        <h2>{t("agenda")}</h2>
        <Button variant="outline" onclick={()=>creating=!creating} disabled={saving}>{t("newCalendar")}</Button>
        <Button onclick={()=>edit()} disabled={!calendars.length||saving||editing||detailLoading}>{t("newEvent")}</Button>
    </header>
    {#if creating}
        <form class="calendar-form" onsubmit={createCalendar}>
            <FormField label={t("name")} required>{#snippet children(control)}<Input {...control} bind:value={calendarName} maxlength={160} disabled={saving}/>{/snippet}</FormField>
            <FormField label={t("color")}>{#snippet children(control)}<input {...control} type="color" bind:value={calendarColor} disabled={saving}/>{/snippet}</FormField>
            <Button type="submit" disabled={saving||!calendarName.trim()}>{t("saveCalendar")}</Button>
        </form>
    {/if}
    <div class="calendar-row">
        <Button variant="outline" onclick={()=>date=shiftDay(date,-7)}>{t("previous")}</Button>
        <Button variant="ghost" onclick={()=>date=localDay(new Date())}>{t("today")}</Button>
        <Button variant="outline" onclick={()=>date=shiftDay(date,7)}>{t("next")}</Button>
        <span>{period}</span>
    </div>
    <FormField label={t("calendar")}>
        {#snippet children(control)}<Select {...control} bind:value={selected}>
            <option value="all">{t("all")}</option>
            {#each calendars as c (c.id)}<option value={c.id}>{c.name}</option>{/each}
        </Select>{/snippet}
    </FormField>
    {#if editing}
        <form class="calendar-form" onsubmit={save}>
            <FormField label={t("eventCalendar")} required>{#snippet children(control)}<Select {...control} bind:value={calendarID} disabled={saving}>
                {#each calendars as c (c.id)}<option value={c.id}>{c.name}</option>{/each}
            </Select>{/snippet}</FormField>
            <FormField label={t("title")} required>{#snippet children(control)}<Input {...control} bind:value={title} maxlength={240} disabled={saving}/>{/snippet}</FormField>
            <label class="calendar-row"><input type="checkbox" checked={allDay} onchange={toggleDay} disabled={saving}/>{t("allDay")}</label>
            <FormField label={t("start")} required>{#snippet children(control)}{#if allDay}<input {...control} type="date" bind:value={start} disabled={saving}/>{:else}<input {...control} type="datetime-local" bind:value={start} disabled={saving}/>{/if}{/snippet}</FormField>
            <FormField label={t("end")} required>{#snippet children(control)}{#if allDay}<input {...control} type="date" bind:value={end} disabled={saving}/>{:else}<input {...control} type="datetime-local" bind:value={end} disabled={saving}/>{/if}{/snippet}</FormField>
            <p class="calendar-muted">{t(allDay?"dateEndHint":"localTime")}</p>
            <FormField label={t("location")}>{#snippet children(control)}<Input {...control} bind:value={location} maxlength={240} disabled={saving}/>{/snippet}</FormField>
            <FormField label={t("details")}>{#snippet children(control)}<textarea {...control} bind:value={description} maxlength={2000} disabled={saving}/>{/snippet}</FormField>
            <div class="calendar-row">
                <FormField label={t("eventStatus")}>{#snippet children(control)}<Select {...control} bind:value={status} disabled={saving}>
                    <option value="confirmed">{t("statusConfirmed")}</option><option value="tentative">{t("statusTentative")}</option><option value="cancelled">{t("statusCancelled")}</option>
                </Select>{/snippet}</FormField>
                <FormField label={t("availability")}>{#snippet children(control)}<Select {...control} bind:value={availability} disabled={saving}>
                    <option value="busy">{t("busy")}</option><option value="free">{t("free")}</option>
                </Select>{/snippet}</FormField>
                <FormField label={t("visibility")}>{#snippet children(control)}<Select {...control} bind:value={visibility} disabled={saving}>
                    <option value="default">{t("visibilityDefault")}</option><option value="public">{t("visibilityPublic")}</option><option value="private">{t("visibilityPrivate")}</option><option value="confidential">{t("visibilityConfidential")}</option>
                </Select>{/snippet}</FormField>
            </div>
            <FormField label={t("organizer")}>{#snippet children(control)}<input {...control} type="email" bind:value={organizer} maxlength={254} disabled={saving}/>{/snippet}</FormField>
            <AttendeesEditor {client} {locale} bind:attendees disabled={saving}/>
            <p class="calendar-muted">{t("localParticipantsHint")}</p>
            <div class="calendar-row">
                <Button type="submit" disabled={saving||!title.trim()}>{t("saveEvent")}</Button>
                <Button type="button" variant="outline" onclick={()=>{editing=false;deleting=false;}} disabled={saving}>{t("cancel")}</Button>
                {#if revision}
                    <Button type="button" variant="outline" disabled={saving} onclick={()=>deleting=true}>{t("deleteEvent")}</Button>
                    {#if deleting}<Button type="button" variant="destructive" onclick={remove} disabled={saving}>{t("deleteConfirm")}</Button>{/if}
                {/if}
            </div>
        </form>
    {/if}
    {#if saveFailed}<InlineStatus tone="error" message={t("errorSave")}/>{/if}
    {#if loading||detailLoading}<InlineStatus message={t("loading")}/>{/if}
    {#if failed}<InlineStatus tone="error" message={t("failed")}/><Button variant="outline" onclick={()=>reload++}>{t("retry")}</Button>{/if}
    {#if !loading&&!failed&&!items.length}<p class="calendar-muted">{t("empty")}</p>{/if}
    {#each items as item (item.id)}
        <button type="button" class="calendar-event" onclick={()=>openEvent(item)} disabled={saving||editing||detailLoading}>
            <span class="calendar-dot" style:background={calendars.find(c=>c.id===item.calendarId)?.color??"currentColor"}></span>
            <span><strong>{item.title}</strong><br/><span class="calendar-muted">{format(item)}{item.allDay?" · "+t("allDay"):""}{item.status==="tentative"?" · "+t("statusTentative"):item.status==="cancelled"?" · "+t("statusCancelled"):""}</span></span>
        </button>
    {/each}
    {#if cursor}<Button variant="outline" onclick={more} disabled={loading}>{t("more")}</Button>{/if}
</div>
