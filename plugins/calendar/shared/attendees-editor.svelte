<script lang="ts">
    import { ObjectSearchBox } from "@milo-platform/view/layout";
    import { Button } from "@milo-platform/ui/button";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Select } from "@milo-platform/ui/select";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { translator, type Locale } from "./i18n";
    import type { Attendee, CalendarClient, ContactRecipient, AttendeeRole, Participation } from "./client";

    let {client,locale,attendees=$bindable(),disabled=false}:{client:CalendarClient;locale:Locale;attendees:Attendee[];disabled?:boolean}=$props();
    let t=$derived(translator(locale));
    let email=$state(""),name=$state(""),picker=$state(false),available=$state(false),failed=$state(false);
    const roles:AttendeeRole[]=["required","optional","non-participant","chair"];
    const states:Participation[]=["needs-action","accepted","declined","tentative","delegated"];
    const roleLabels={required:"roleRequired",optional:"roleOptional","non-participant":"roleNonParticipant",chair:"roleChair"} as const;
    const participationLabels={"needs-action":"needsAction",accepted:"accepted",declined:"declined",tentative:"statusTentative",delegated:"delegated"} as const;
    $effect(()=>{
        const api=client.contactSearch;
        let active=true;available=false;
        if(api)void api.available().then(value=>{if(active)available=value;}).catch(()=>{});
        return()=>{active=false;};
    });
    function add(address:string,displayName:string){
        if(disabled)return;
        const value=address.trim();
        if(!/^[^\s@<>]+@[^\s@<>]+$/.test(value)||new TextEncoder().encode(value).length>254||
            attendees.length>=12||attendees.some(a=>a.email.toLowerCase()===value.toLowerCase())){
            failed=true;return;
        }
        let bounded="";
        for(const point of displayName.trim()){
            if(new TextEncoder().encode(bounded+point).length>80)break;
            bounded+=point;
        }
        attendees=[...attendees,{email:value,name:bounded,role:"required",participation:"needs-action"}];
        email="";name="";failed=false;
    }
    function load(term:string,signal:AbortSignal){
        return client.contactSearch?.search(term,signal)??Promise.resolve([]);
    }
    const keyOf=(item:ContactRecipient)=>item.id+":"+item.email;
</script>
<fieldset class="calendar-form" {disabled}>
    <legend>{t("attendees")} ({attendees.length}/12)</legend>
    {#each attendees as attendee,index (attendee.email.toLowerCase())}
        <div class="calendar-form">
            <div class="calendar-row">
                <span>{attendee.name?attendee.name+" · ":""}{attendee.email}</span>
                <Button type="button" variant="ghost" {disabled} onclick={()=>attendees=attendees.filter((_,i)=>i!==index)}>{t("removeAttendee")}</Button>
            </div>
            <FormField label={t("attendeeRole")}>{#snippet children(control)}
                <Select {...control} bind:value={attendee.role} {disabled}>
                    {#each roles as role}<option value={role}>{t(roleLabels[role])}</option>{/each}
                </Select>
            {/snippet}</FormField>
            <FormField label={t("participation")}>{#snippet children(control)}
                <Select {...control} bind:value={attendee.participation} {disabled}>
                    {#each states as state}<option value={state}>{t(participationLabels[state])}</option>{/each}
                </Select>
            {/snippet}</FormField>
        </div>
    {/each}
    {#if attendees.length<12}
        <FormField label={t("attendeeEmail")}>{#snippet children(control)}<input {...control} type="text" inputmode="email" bind:value={email} maxlength={254} {disabled}/>{/snippet}</FormField>
        <FormField label={t("name")}>{#snippet children(control)}<input {...control} bind:value={name} maxlength={80} {disabled}/>{/snippet}</FormField>
        <div class="calendar-row">
            <Button type="button" variant="outline" disabled={disabled||!email.trim()} onclick={()=>add(email,name)}>{t("addAttendee")}</Button>
            {#if available}<Button type="button" variant="ghost" {disabled} aria-expanded={picker} onclick={()=>picker=!picker}>{t("searchContacts")}</Button>{/if}
        </div>
        {#if picker&&available&&!disabled}
            <ObjectSearchBox label={t("searchContacts")} clearLabel={t("clearSearch")} minimum={2} {load} {keyOf} empty={t("noContacts")} failed={t("contactsFailed")} select={(item)=>{add(item.email,item.name);}}>
                {#snippet result(item)}{item.name} · {item.email}{/snippet}
            </ObjectSearchBox>
        {/if}
    {/if}
    {#if failed}<InlineStatus tone="error" message={t("invalidAttendee")}/>{/if}
</fieldset>
