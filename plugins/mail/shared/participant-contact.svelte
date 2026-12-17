<script lang="ts">
    import { onDestroy } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import type { MessageParticipant } from "./client";
    import type { ContactRecipients,ContactRecipient } from "./contact-recipients";
    import type { Translate } from "./i18n";
    let {item,api,t}:{item:MessageParticipant;api?:ContactRecipients;t:Translate}=$props();
    let matches=$state.raw<ContactRecipient[]>();
    let busy=$state(false);
    let failed=$state(false);
    const lifetime=new AbortController();
    onDestroy(()=>lifetime.abort());
    async function find(){
        if(!api||busy)return;
        busy=true;failed=false;
        try{
            const result=await api.find(item.email,lifetime.signal);
            if(!lifetime.signal.aborted)matches=result;
        }catch{if(!lifetime.signal.aborted)failed=true;}
        finally{if(!lifetime.signal.aborted)busy=false;}
    }
    async function open(id?:string){
        if(!api||busy)return;
        busy=true;failed=false;
        try{
            const ok=id?await api.open(item.email,id):await api.add(item.name||"",item.email);
            if(!ok)throw new Error("contact unavailable");
            if(!lifetime.signal.aborted)matches=undefined;
        }catch{if(!lifetime.signal.aborted)failed=true;}
        finally{if(!lifetime.signal.aborted)busy=false;}
    }
</script>
<div class="mail-stack">
    <div class="mail-flex mail-html-controls">
        <span class="mail-muted">{t(item.role==="from"?"participantFrom":item.role==="replyTo"?"participantReplyTo":item.role)}</span>
        <span>{item.name ? item.name+" · " : ""}{item.email}</span>
        {#if api}<Button variant="ghost" disabled={busy} onclick={find}>{t("findContact")}</Button>{/if}
    </div>
    {#if matches}
        {#if matches.length>1}<InlineStatus message={t("participantAmbiguous")} />{/if}
        {#each matches as match (match.id+":"+match.email)}
            <Button variant="outline" disabled={busy} onclick={()=>open(match.id)}>{match.name} · {match.email}</Button>
        {:else}
            <Button variant="outline" disabled={busy} onclick={()=>open()}>{t("addContact")}</Button>
        {/each}
    {/if}
    {#if failed}<InlineStatus tone="error" message={t("contactsUnavailable")} />{/if}
</div>
