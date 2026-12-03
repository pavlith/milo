<script lang="ts">
    import { onMount, untrack } from "svelte";
    import type { Draft, MailClient, Locale } from "./client";
    import { translator } from "./i18n";
    import { observeStatus } from "./status.svelte";
    import Button from "./button.svelte";
    import { latestRequest } from "./pagination";
    let {client,locale,mobile=false}:{client:MailClient;locale:Locale;mobile?:boolean}=$props();
    let t=$derived(translator(locale));
    let items=$state.raw<Draft[]>([]);
    let next=$state(""), failed=$state(false),loading=$state(false),open=$state(false);
    const request=latestRequest();
    observeStatus(untrack(()=>client),()=>{if(open)void refresh();});
    async function refresh(more=false){
        const current=request.begin();
        loading=true;failed=false;
        try{
            const page=await client.drafts(more?next:"");
            if(!current())return;
            const visible=page.slice(0,20);
            items=more?[...items,...visible.filter(item=>!items.some(old=>old.id===item.id))]:visible;
            next=page.length>20?visible[visible.length-1].id:"";
        }catch{if(current())failed=true;}finally{if(current())loading=false;}
    }
    async function launch(id?:string){
        failed=false;
        try{if(id)await client.openDraft(id);else await client.newDraft();}
        catch{failed=true;}
    }
    onMount(()=>()=>request.invalidate());
</script>
<div class={["mail-draft-navigation",mobile&&"mail-stack"]}>
    <Button variant="primary" onclick={()=>launch()}>+ {t("compose")}</Button>
    <button type="button" class="mail-sidebar-link" aria-expanded={open} onclick={()=>{open=!open;if(open)void refresh();}}>{t("drafts")}</button>
    {#if failed}<p class="mail-error" role="alert">{t("draftOpenFailed")}</p>{/if}
    {#if open}
        {#if loading&&!items.length}<p class="mail-muted">{t("loading")}</p>
        {:else if !items.length}<p class="mail-muted">{t("draftEmpty")}</p>{/if}
        {#each items as item (item.id)}
            <button type="button" class="mail-folder mail-draft-item" onclick={()=>launch(item.id)} title={item.subject||t("noSubject")}>
                <span class="mail-clip">{item.subject||t("noSubject")}</span>
                <span class="mail-muted">{t(item.state==="sent"?"sentLocal":item.state==="sending"?"sending":item.state==="uncertain"?"uncertain":"draft")}</span>
            </button>
        {/each}
        {#if next}<Button disabled={loading} onclick={()=>refresh(true)}>{t("draftMore")}</Button>{/if}
        {#if failed}<Button onclick={()=>refresh()}>{t("retry")}</Button>{/if}
    {/if}
</div>
