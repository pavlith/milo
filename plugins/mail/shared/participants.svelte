<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import type { MailClient, ParticipantPage } from "./client";
    import type { Translate } from "./i18n";
    import ParticipantContact from "./participant-contact.svelte";
    let {client,resource,t,revision}: {client:MailClient;resource:string;t:Translate;revision:number}=$props();
    let expanded=$state(false);
    let page=$state.raw<ParticipantPage>();
    let failed=$state(false);
    let loading=$state(false);
    let available=$state(false);
    $effect(()=>{
        const target=resource, transport=client;
        void revision;
        if(!expanded)return;
        const controller=new AbortController();
        page=undefined;failed=false;loading=true;available=false;
        void transport.participants(target,controller.signal).then(result=>{
            if(!controller.signal.aborted)page=result;
        }).catch(()=>{if(!controller.signal.aborted)failed=true;}).finally(()=>{if(!controller.signal.aborted)loading=false;});
        void transport.contactMail?.available("find").then(value=>{if(!controller.signal.aborted)available=value;}).catch(()=>{});
        return ()=>controller.abort();
    });
</script>
<section class="mail-chrome mail-stack">
    <Button variant="ghost" aria-expanded={expanded} onclick={()=>expanded=!expanded}>{t("messageParticipants")}</Button>
    {#if expanded}
        <p class="mail-muted">{t("participantIdentityHint")}</p>
        {#if loading}<InlineStatus message={t("loading")} />{/if}
        {#if failed}<InlineStatus tone="error" message={t("participantsFailed")} />{/if}
        {#if page}
            {#if page.partial}<InlineStatus message={t("participantsPartial")} />{/if}
            {#each page.items as item (item.role+":"+item.email)}
                <ParticipantContact {item} api={available?client.contactMail:undefined} {t} />
            {/each}
        {/if}
    {/if}
</section>
