<script lang="ts">
    import { Input } from "@milo-platform/ui/input";
    import { Textarea } from "@milo-platform/ui/textarea";
    import { Select } from "@milo-platform/ui/select";
    import { onMount, untrack } from "svelte";
    import { blankDraft, draftArgs, type Draft, type Account, type Locale, type MailClient } from "./client";
    import { translator, jobLabel } from "./i18n";
    import { observeStatus } from "./status.svelte";
    import ContactRecipients from "./contact-recipients.svelte";
    import { Button } from "@milo-platform/ui/button";
    let { client, locale, id, mobile=false, onTitle, onDirty }: {client:MailClient;locale:Locale;id:string;mobile?:boolean;onTitle?:(subject:string)=>void;onDirty?:(value:boolean)=>void}=$props();
    let t=$derived(translator(locale));
    let draft=$state<Draft>();
    let contactPickerAvailable = $state(false);
    let recipientEdited = $state(false);
    let accounts=$state.raw<Account[]>([]);
    let next=$state("");
    let loaded=$state(false), loadFailed=$state(false), saving=$state(false), failed=$state(false), limit=$state(false), sending=$state(false), sendRejected=$state(false);
    let baseline=$state("");
    let alive=true;
    const job=observeStatus(untrack(()=>client),()=>{if(draft?.state==="sending"&&!saving)void load();});
    const fingerprint=(d:Draft)=>JSON.stringify([d.account,d.to,d.cc,d.bcc,d.subject,d.body]);
    let dirty=$derived(!!draft && fingerprint(draft)!==baseline);
    $effect(()=>onDirty?.(dirty||saving));
    let locked=$derived(!draft||draft.state!=="draft"||sending||sendRejected);
    let own=$derived(job.lastStarted&&job.current?.id===job.lastStarted&&job.current.kind==="send"?job.current:undefined);
    let handled="";
    async function more(){
        try{
            const page=await client.accounts(next,true);
            if(!alive)return;
            accounts=[...accounts,...page.accounts];next=page.next;
        }catch{if(alive)loadFailed=true;}
    }
    function title(subject:string){onTitle?.(subject.replace(/[\u0000-\u001f\u007f]/g," ").trim().slice(0,160));}
    async function load(){
        try{
            const value=await client.draft(id);
            if(!alive)return;
            draft=value??blankDraft(id,accounts[0]?.id);
            sendRejected=false;
            baseline=fingerprint(draft);loaded=true;loadFailed=false;
            title(draft.subject);
        }catch{if(alive)loadFailed=true;}
    }
    async function save():Promise<boolean>{
        if(!draft||draft.state!=="draft"||saving||!draft.account)return false;
        const snapshot=$state.snapshot(draft);
        try{draftArgs(snapshot);}catch{limit=true;return false;}
        saving=true;failed=false;limit=false;
        try{
            await client.saveDraft(snapshot);
            if(!alive||!draft)return false;
            draft.version=snapshot.version+1;
            baseline=fingerprint(snapshot);
            title(snapshot.subject);
            return true;
        }catch{if(alive)failed=true;return false;}
        finally{if(alive)saving=false;}
    }
    $effect(()=>{
        if(!dirty||locked||saving||failed||limit||!draft?.account)return;
        const timer=setTimeout(()=>void save(),450);
        return()=>clearTimeout(timer);
    });
    function edited(){failed=false;limit=false;}
    async function send(){
        if(!draft||locked||saving||job.busy)return;
        sending=true;
        if((dirty||!draft.version)&&!(await save())){sending=false;return;}
        if(!alive||!draft)return;
        if(!(await job.start("send",{id:draft.id,version:String(draft.version)}))){sending=false;sendRejected=true;}
    }
    $effect(()=>{
        if(own&&own.state!=="running"&&own.id!==handled){
            handled=own.id??"";
            untrack(()=>void (async()=>{try{await load();}finally{sending=false;}})());
        }
    });
    // A completed send may be replaced by another global job before polling.
    $effect(()=>{
        if(!sending || !job.lastStarted || !job.current || job.current.id===job.lastStarted || job.busy) return;
        untrack(()=>void (async()=>{try{await load();}finally{sending=false;}})());
    });
    onMount(()=>{
        void more().then(load);
        void client.contactMail?.available().then((value) => { if (alive) contactPickerAvailable = value; }).catch(() => {});
        return()=>{alive=false;};
    });
</script>
<div class={["mail-ui milo-form mail-chrome mail-stack mail-composer",mobile&&"mail-touch"]}>
    {#if loadFailed}<p class="mail-error" role="alert">{t("draftOpenFailed")}</p><Button variant="outline" onclick={load}>{t("retry")}</Button>
    {:else if !loaded||!draft}<p role="status">{t("draftLoading")}</p>
    {:else}
        <div class="mail-flex">
            <Button variant="primary" loading={job.busy} disabled={locked||saving||!draft.account||!(draft.to||draft.cc||draft.bcc)} onclick={send}>{t("sendMail")}</Button>
            <Button variant="outline" disabled={locked||saving||!draft.account||(!dirty&&draft.version>0)} onclick={()=>save()}>{t("saveDraft")}</Button>
            <span class="mail-muted" role="status">{t(draft.state==="sent"?"sentLocal":draft.state==="uncertain"?"uncertain":draft.state==="sending"||sending?"sending":dirty?"draftUnsaved":draft.version?"draftSaved":"draft")}</span>
        </div>
        {#if own&&own.state!=="running"}<p class:mail-error={own.state==="failed"} role="status">{t(jobLabel(own))}</p>{/if}
        {#if failed}<p class="mail-error" role="alert">{t("draftFailed")}</p>{/if}
        {#if limit}<p class="mail-error" role="alert">{t("draftLimit")}</p>{/if}
        {#if sendRejected}<p class="mail-error" role="alert">{t("draftSendRejected")}</p><Button variant="outline" disabled={job.busy} onclick={load}>{t("retry")}</Button>{/if}
        {#if draft.state==="uncertain"}<p role="alert">{t("sendUncertain")}</p>{/if}
        {#if !accounts.length}<p class="mail-muted">{t("noAccounts")} <Button variant="ghost" onclick={()=>client.settings("add").catch(()=>{loadFailed=true;})}>{t("settings")}</Button></p>{/if}
        <label>{t("account")}
            <Select bind:value={draft.account} disabled={locked} onchange={edited}>
                <option value="">{t("account")}</option>
                {#if draft.account&&!accounts.some(a=>a.id===draft?.account)}<option value={draft.account}>{draft.account}</option>{/if}
                {#each accounts as item (item.id)}<option value={item.id}>{item.address}</option>{/each}
            </Select>
        </label>
        {#if next}<Button variant="outline" onclick={()=>more()}>{t("moreAccounts")}</Button>{/if}
        <label>{t("to")}<Input bind:value={draft.to} oninput={() => { edited(); recipientEdited = true; }} disabled={locked} maxlength={512} /></label>
        {#if contactPickerAvailable && client.contactMail && !locked}
            <ContactRecipients api={client.contactMail} {t} value={draft.to} active={recipientEdited}
                change={(value) => { if (draft) draft.to = value; recipientEdited = false; edited(); }} />
        {/if}
        <label>{t("cc")}<Input bind:value={draft.cc} oninput={edited} disabled={locked} maxlength={512}/></label>
        <label>{t("bcc")}<Input bind:value={draft.bcc} oninput={edited} disabled={locked} maxlength={512}/></label>
        <label>{t("subject")}<Input bind:value={draft.subject} oninput={edited} disabled={locked} maxlength={512}/></label>
        <label class="mail-compose-body">{t("body")}<Textarea bind:value={draft.body} oninput={edited} disabled={locked} maxlength={5000} rows={12}></Textarea></label>
        <p class="mail-muted">{t("draftCloseHint")}</p>
    {/if}
</div>
