<script lang="ts">
    import { untrack, onMount, onDestroy } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Textarea } from "@milo-platform/ui/textarea";
    import { Select } from "@milo-platform/ui/select";
    import { Toolbar, ToolbarSpacer } from "@milo-platform/ui/toolbar";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { CollectionView } from "@milo-platform/plugin-ui/view";
    import { paged } from "@milo-platform/view/pagination";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { translator, type Locale } from "./i18n";
    import { newID,type CalendarClient,type Calendar,type CalendarEvent,type Cursor,type EventStatus,type Availability,type Visibility,type Attendee } from "./client";
    import AttendeesEditor from "./attendees-editor.svelte";
    import { dateInput,dateTimeInput,localDay,parseDate,shiftDay,weekWindow } from "./dates";
    let { client, locale, resource = "all", initialEventID, onDirty, onDataChanged }: {
        client: CalendarClient; locale: Locale; resource?: string; initialEventID?: string;
        onDirty?: (dirty: boolean) => void;
        onDataChanged?: (refresh: () => void) => () => void;
    } = $props();
    let t=$derived(translator(locale));
    let date=$state.raw(localDay(new Date()));
    let selected=$state(untrack(()=>resource));
    let calendars=$state.raw<Calendar[]>([]);
    let catalogFailed = $state(false);
    let saving = $state(false), saveFailed = $state(false);
    let creating = $state(false), editing = $state(false);
    const defaultColor = "#2563eb";
    let calendarName = $state(""), calendarColor = $state(defaultColor);
    let deleteDialog = $state<ConfirmDialog>();
    let eventBaseline = $state("");
    let eventID=$state(""),revision=$state(0),calendarID=$state(""),title=$state(""),location=$state(""),description=$state("");
    let allDay=$state(false),start=$state(""),end=$state("");
    let status=$state<EventStatus>("confirmed"),availability=$state<Availability>("busy"),visibility=$state<Visibility>("default");
    let organizer=$state(""),attendees=$state<Attendee[]>([]);
    let detailLoading=$state(false);
    let detailRequest:AbortController|undefined;
    let original:CalendarEvent|undefined;
    let originalStart="",originalEnd="";
    let calendarRequest: AbortController | undefined;
    let alive = true;
    const events = paged(
        async (after: Cursor | undefined, signal) => {
            const window = weekWindow(date);
            const filter = selected === "all" ? {} : { calendarId: selected };
            const page = await client.events({ ...window, ...filter, after }, signal);
            return { items: page.items, next: page.next };
        },
        undefined,
        (item) => item.id
    );

    function eventDraft() {
        return JSON.stringify([calendarID, title, location, description, allDay, start, end,
            status, availability, visibility, organizer,
            attendees.map(({ name, email, role, participation }) => [name, email, role, participation])]);
    }
    const dirty = $derived(saving ||
        (creating && (calendarName !== "" || calendarColor !== defaultColor)) ||
        (editing && eventDraft() !== eventBaseline));
    $effect(() => onDirty?.(dirty));
    $effect(() => { selected = resource; });
    $effect(() => {
        // Changing the week or calendar replaces the cursor and in-flight page.
        void date;
        void selected;
        void client;
        untrack(() => {
            events.invalidate(true);
            void events.refresh();
        });
    });

    async function loadCalendars() {
        calendarRequest?.abort();
        const current = new AbortController();
        calendarRequest = current;
        catalogFailed = false;
        try {
            const values = await client.calendars(current.signal);
            if (!current.signal.aborted) calendars = values;
        } catch {
            if (!current.signal.aborted) catalogFailed = true;
        }
    }

    async function refresh() {
        await Promise.all([loadCalendars(), events.refresh()]);
    }

    onMount(() => {
        void loadCalendars();
        return onDataChanged?.(() => { void refresh(); });
    });
    onDestroy(() => {
        alive = false;
        detailRequest?.abort();
        calendarRequest?.abort();
        events.invalidate();
    });

    function toggleCalendarForm() {
        creating = !creating;
        calendarName = "";
        calendarColor = defaultColor;
        saveFailed = false;
    }
    async function createCalendar(e:SubmitEvent){
        e.preventDefault();if(saving||!calendarName.trim())return;
        saving=true;saveFailed=false;
        try{await client.saveCalendar({id:newID(),name:calendarName,color:calendarColor,revision:0});
            if (alive) { toggleCalendarForm(); void loadCalendars(); }
        }catch{if(alive)saveFailed=true;}
        finally{if(alive)saving=false;}
    }
    $effect(() => {
        const id = initialEventID;
        if (id) untrack(() => void openEvent({ id }));
    });
    async function openEvent(item:Pick<CalendarEvent, "id">){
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
        saveFailed=false;editing=true;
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
        eventBaseline = eventDraft();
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
        try{await client.saveEvent(value);if (alive) { editing = false; void events.refresh(); }}
        catch{if(alive)saveFailed=true;}
        finally{if(alive)saving=false;}
    }
    async function remove() {
        if (!revision || saving) return;
        saving = true;
        saveFailed = false;
        try {
            await client.deleteEvent({ id: eventID, revision });
            if (alive) { editing = false; void events.refresh(); }
        } finally {
            if (alive) saving = false;
        }
    }
    function format(e:CalendarEvent){
        const f=new Intl.DateTimeFormat(locale,e.allDay?{dateStyle:"medium",timeZone:"UTC"}:{dateStyle:"medium",timeStyle:"short"});
        return f.format(e.start*1000)+" – "+f.format((e.end-(e.allDay?86400:0))*1000);
    }
    let period=$derived(new Intl.DateTimeFormat(locale,{dateStyle:"medium"}).format(date)+" – "+new Intl.DateTimeFormat(locale,{dateStyle:"medium"}).format(shiftDay(date,6)));
</script>
<div class="calendar-surface milo-form">
    <Toolbar aria-label={t("agenda")}>
        <h2>{t("agenda")}</h2>
        <ToolbarSpacer />
        <Button variant="outline" onclick={toggleCalendarForm} disabled={saving}>{t(creating ? "cancel" : "newCalendar")}</Button>
        <Button onclick={()=>edit()} disabled={!calendars.length||saving||editing||detailLoading}>{t("newEvent")}</Button>
    </Toolbar>
    {#if creating}
        <form class="calendar-form" onsubmit={createCalendar}>
            <FormField label={t("name")} required>{#snippet children(control)}<Input {...control} bind:value={calendarName} maxlength={160} disabled={saving}/>{/snippet}</FormField>
            <FormField label={t("color")}>{#snippet children(control)}<input {...control} type="color" bind:value={calendarColor} disabled={saving}/>{/snippet}</FormField>
            <Button type="submit" disabled={saving||!calendarName.trim()}>{t("saveCalendar")}</Button>
        </form>
    {/if}
    <Toolbar aria-label={period}>
        <Button variant="outline" onclick={()=>date=shiftDay(date,-7)}>{t("previous")}</Button>
        <Button variant="ghost" onclick={()=>date=localDay(new Date())}>{t("today")}</Button>
        <Button variant="outline" onclick={()=>date=shiftDay(date,7)}>{t("next")}</Button>
        <span>{period}</span>
    </Toolbar>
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
            <FormField label={t("details")}>{#snippet children(control)}<Textarea {...control} bind:value={description} maxlength={2000} disabled={saving}/>{/snippet}</FormField>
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
            <Toolbar>
                <Button type="submit" disabled={saving||!title.trim()}>{t("saveEvent")}</Button>
                <Button type="button" variant="outline" onclick={() => { editing = false; saveFailed = false; }} disabled={saving}>{t("cancel")}</Button>
                {#if revision}
                    <Button type="button" variant="outline" disabled={saving} onclick={(event: MouseEvent & { currentTarget: HTMLButtonElement }) => deleteDialog?.show(event.currentTarget)}>{t("deleteEvent")}</Button>
                {/if}
            </Toolbar>
        </form>
    {/if}
    {#if saveFailed}<InlineStatus tone="error" message={t("errorSave")}/>{/if}
    {#if detailLoading}<InlineStatus message={t("loading")} />{/if}
    {#if catalogFailed}
        <InlineStatus tone="error" message={t("failed")} />
        <Button variant="outline" onclick={loadCalendars}>{t("retry")}</Button>
    {/if}
    <CollectionView page={events} loading={t("loading")} failed={t("failed")} empty={t("empty")}
        next={events.next ? { label: t("more"), load: events.more } : undefined}>
        {#snippet retry()}<Button variant="outline" onclick={events.retry}>{t("retry")}</Button>{/snippet}
        {#each events.items as item (item.id)}
            <button type="button" class="calendar-event" onclick={() => openEvent(item)} disabled={saving || editing || detailLoading}>
                <span class="calendar-dot" style:background={calendars.find((c) => c.id === item.calendarId)?.color ?? "currentColor"}></span>
                <span><strong>{item.title}</strong><br/><span class="calendar-muted">{format(item)}{item.allDay?" · "+t("allDay"):""}{item.status==="tentative"?" · "+t("statusTentative"):item.status==="cancelled"?" · "+t("statusCancelled"):""}</span></span>
            </button>
        {/each}
    </CollectionView>
</div>
<ConfirmDialog bind:this={deleteDialog} title={t("deleteEvent")} description={title}
    confirmLabel={t("deleteConfirm")} cancelLabel={t("cancel")} errorMessage={t("errorSave")}
    confirm={remove} destructive />
