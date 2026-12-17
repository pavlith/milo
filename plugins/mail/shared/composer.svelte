<script lang="ts">
    import { FormField, FormRow } from "@milo-platform/ui/form-field";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { Input } from "@milo-platform/ui/input";
    import { Textarea } from "@milo-platform/ui/textarea";
    import { Select } from "@milo-platform/ui/select";
    import { onMount, untrack } from "svelte";
    import { blankDraft, draftArgs, type Draft, type Account, type Locale, type MailClient, type DraftAttachmentStatus, type ForwardAttachment, maxDraftFileBytes } from "./client";
    import { translator, jobLabel, type Label } from "./i18n";
    import { observeStatus } from "./status.svelte";
    import ContactRecipients from "./contact-recipients.svelte";
    import { Button } from "@milo-platform/ui/button";
    let { client, locale, id, mobile=false, onTitle, onDirty, onDelivery }: {client:MailClient;locale:Locale;id:string;mobile?:boolean;onTitle?:(subject:string)=>void;onDirty?:(value:boolean)=>void;onDelivery?:(ok:boolean,key:Label)=>void}=$props();
    let t=$derived(translator(locale));
    let draft=$state<Draft>();
    let contactPickerAvailable = $state(false);
    let recipientEdited = $state<"to"|"cc"|"bcc"|undefined>();
    let accounts=$state.raw<Account[]>([]);
    let next=$state("");
    let loaded=$state(false), loadFailed=$state(false), saving=$state(false), failed=$state(false), limit=$state(false), sending=$state(false), sendRejected=$state(false);
    let baseline=$state("");
    let alive=true;
    const attachmentLifetime=new AbortController();
    let attachments=$state.raw<DraftAttachmentStatus>();
    let attachmentBusy=$state(false);
    let attachmentFailed=$state(false);
    let fileInput=$state<HTMLInputElement>();
    let attachmentPending=$derived(attachments?.pending ?? false);
    const job=observeStatus(untrack(()=>client),()=>{if(draft?.state==="sending"&&!saving)void load();});
    const fingerprint=(d:Draft)=>JSON.stringify([d.account,d.to,d.cc,d.bcc,d.subject,d.body]);
    let dirty=$derived(!!draft && fingerprint(draft)!==baseline);
    $effect(()=>onDirty?.(dirty||saving||attachmentBusy));
    let locked=$derived(!draft||draft.state!=="draft"||sending||sendRejected||attachmentBusy);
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
            if(value){
                try { const result=await client.draftAttachments(id,attachmentLifetime.signal); if(alive)attachments=result; }
                catch { if(alive)attachmentFailed=true; }
            }else attachments=undefined;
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
    async function changeAttachment(work:(version:number)=>Promise<void>){
        if(!draft||locked||saving||job.busy||!draft.account)return;
        attachmentBusy=true;attachmentFailed=false;
        let attempted=false;
        try{
            if((dirty||!draft.version)&&!(await save()))return;
            if(!alive||!draft)return;
            attempted=true;
            await work(draft.version);
        }catch{if(alive)attachmentFailed=true;}
        finally{
            if(alive&&attempted)await load();
            if(alive)attachmentBusy=false;
        }
    }
    function attachSelected(event:Event){
        const input=event.currentTarget as HTMLInputElement;
        const file=input.files?.[0];
        input.value="";
        if(!file)return;
        if(file.size>maxDraftFileBytes){attachmentFailed=true;return;}
        void changeAttachment(version=>client.importDraftFile(id,version,file,attachmentLifetime.signal));
    }
    function forwardFile(item:ForwardAttachment){
        void changeAttachment(version=>client.editDraftAttachment(id,version,"forward",{section:item.section,digest:item.digest}));
    }
    async function send(){
        if(!draft||locked||saving||job.busy||attachmentPending)return;
        sending=true;
        if((dirty||!draft.version)&&!(await save())){sending=false;return;}
        if(!alive||!draft)return;
        if(!(await job.start("send",{id:draft.id,version:String(draft.version)}))){sending=false;sendRejected=true;}
    }
    $effect(()=>{
        if(own&&own.state!=="running"&&own.id!==handled){
            handled=own.id??"";
            if (own.state === "done" || own.state === "failed") onDelivery?.(own.state === "done", jobLabel(own));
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
        return()=>{alive=false;attachmentLifetime.abort();};
    });
</script>
<div class={["mail-ui milo-form mail-chrome mail-stack mail-composer",mobile&&"mail-touch"]}>
    {#if loadFailed}<ErrorState class="mail-error" message={t("draftOpenFailed")}>
        {#snippet retry()}<Button variant="outline" onclick={load}>{t("retry")}</Button>{/snippet}
    </ErrorState>
    {:else if !loaded||!draft}<LoadingState message={t("draftLoading")} />
    {:else}
        {@const current = draft}
        <Toolbar aria-label={t("draft")}>
            <Button variant="primary" loading={job.busy} disabled={locked||saving||attachmentPending||!draft.account||!(draft.to||draft.cc||draft.bcc)} onclick={send}>{t("sendMail")}</Button>
            <Button variant="outline" disabled={locked||saving||!draft.account||(!dirty&&draft.version>0)} onclick={()=>save()}>{t("saveDraft")}</Button>
            <InlineStatus class="mail-muted" message={t(draft.state==="sent"?"sentLocal":draft.state==="uncertain"?"uncertain":draft.state==="sending"||sending?"sending":dirty?"draftUnsaved":draft.version?"draftSaved":"draft")} />
        </Toolbar>
        {#if own&&own.state!=="running"}
            {#if own.state==="failed"}<ErrorState class="mail-error" message={t(jobLabel(own))} />
            {:else}<InlineStatus message={t(jobLabel(own))} />{/if}
        {/if}
        {#if failed}<ErrorState class="mail-error" message={t("draftFailed")} />{/if}
        {#if limit}<ErrorState class="mail-error" message={t("draftLimit")} />{/if}
        {#if sendRejected}<ErrorState class="mail-error" message={t("draftSendRejected")} /><Button variant="outline" disabled={job.busy} onclick={load}>{t("retry")}</Button>{/if}
        {#if draft.state==="uncertain"}<ErrorState message={t("sendUncertain")} />{/if}
        {#if draft.delivery}
            <p class="mail-muted">{t(draft.delivery.state==="accepted"?"smtpAccepted":draft.delivery.state==="failed"?"smtpAttemptFailed":draft.delivery.state==="uncertain"?"sendUncertain":"sending")}{draft.delivery.code ? " · SMTP " + draft.delivery.code : ""}</p>
        {/if}
        {#if !accounts.length}<p class="mail-muted">{t("noAccounts")} <Button variant="ghost" onclick={()=>client.settings("add").catch(()=>{loadFailed=true;})}>{t("settings")}</Button></p>{/if}
        {#if draft.response}
            <p class="mail-muted">{t(draft.response.mode === "reply" ? "reply" : draft.response.mode === "reply-all" ? "replyAll" : "forward")}</p>
            {#if draft.response.quotePartial}<InlineStatus message={t("responseQuotePartial")} />{/if}
            {#if draft.response.attachmentsOmitted}<InlineStatus message={t("forwardAttachmentsOmitted")} />{/if}
        {/if}
        <FormField label={t("account")} disabled={locked || !!draft?.response}>
            {#snippet children(control)}<Select {...control} bind:value={current.account} onchange={edited} disabled={locked || !!draft?.response}>
                <option value="">{t("account")}</option>
                {#if current.account&&!accounts.some(a=>a.id===current.account)}<option value={current.account}>{current.account}</option>{/if}
                {#each accounts as item (item.id)}<option value={item.id}>{item.address}</option>{/each}
            </Select>{/snippet}
        </FormField>
        {#if next}<Button variant="outline" onclick={()=>more()}>{t("moreAccounts")}</Button>{/if}
        <FormField label={t("to")} disabled={locked}>
            {#snippet children(control)}<Input {...control} bind:value={current.to} oninput={() => { edited(); recipientEdited = "to"; }} maxlength={512} />{/snippet}
        </FormField>
        {#if contactPickerAvailable && client.contactMail && !locked}
            <ContactRecipients api={client.contactMail} {t} value={draft.to} {mobile} active={recipientEdited==="to"}
                change={(value) => { if (draft) draft.to = value; recipientEdited = undefined; edited(); }} />
        {/if}
        {#if mobile}{@render copyFields(current)}
        {:else}<FormRow>{@render copyFields(current)}</FormRow>{/if}
        <FormField label={t("subject")} disabled={locked}>
            {#snippet children(control)}<Input {...control} bind:value={current.subject} oninput={edited} maxlength={512}/>{/snippet}
        </FormField>
        <div class="mail-compose-body">
            <FormField label={t("body")} disabled={locked}>
                {#snippet children(control)}<Textarea {...control} bind:value={current.body} oninput={edited} maxlength={5000} rows={12} />{/snippet}
            </FormField>
        </div>
        <section class="mail-stack" aria-label={t("attachments")}>
            <strong>{t("attachments")}</strong>
            <input type="file" hidden bind:this={fileInput} onchange={attachSelected} disabled={locked||saving||job.busy||attachmentPending} />
            <div class="mail-flex mail-html-controls">
                <Button variant="outline" disabled={locked||saving||job.busy||attachmentPending||!current.account} onclick={()=>fileInput?.click()}>{t("attachFile")}</Button>
                <span class="mail-muted">{t("outgoingAttachmentLimit")}</span>
            </div>
            {#each attachments?.items ?? [] as item (item.id)}
                <div class="mail-flex mail-html-controls">
                    <span>{item.name}</span><span class="mail-muted">{Math.ceil(item.size/1024)} KiB</span>
                    <Button variant="ghost" disabled={locked||saving||job.busy} onclick={()=>changeAttachment(version=>client.editDraftAttachment(id,version,"remove",{id:item.id}))}>{t("removeDraftAttachment")}</Button>
                </div>
            {/each}
            {#if !locked && attachments?.original.length}
                <p class="mail-muted">{t("originalCachedAttachments")}</p>
                {#each attachments.original as item (item.section)}
                    <div class="mail-flex mail-html-controls">
                        <span>{item.name}</span>
                        <Button variant="outline" disabled={saving||job.busy||attachmentPending} onclick={()=>forwardFile(item)}>{t("attachOriginal")}</Button>
                    </div>
                {/each}
            {/if}
            {#if attachmentPending && !attachmentBusy}
                <InlineStatus message={t("draftAttachmentPending")} />
                <Button variant="outline" disabled={locked||saving||job.busy} onclick={()=>changeAttachment(version=>client.editDraftAttachment(id,version,"discard-pending"))}>{t("discardPendingAttachment")}</Button>
            {/if}
            {#if attachmentBusy}<InlineStatus message={t("contentRunning")} />{/if}
            {#if attachmentFailed}<ErrorState message={t("draftAttachmentFailed")} />{/if}
        </section>
        <p class="mail-muted">{t("draftCloseHint")}</p>
    {/if}
</div>

{#snippet copyFields(current: Draft)}
    <div class="mail-stack">
        <FormField label={t("cc")} disabled={locked}>
        {#snippet children(control)}<Input {...control} bind:value={current.cc} oninput={() => {edited();recipientEdited="cc";}} maxlength={512}/>{/snippet}
    </FormField>
        {#if contactPickerAvailable && client.contactMail && !locked}
            <ContactRecipients api={client.contactMail} {t} value={current.cc} {mobile} active={recipientEdited==="cc"}
                change={(value)=>{if(draft)draft.cc=value;recipientEdited=undefined;edited();}} />
        {/if}
    </div>
    <div class="mail-stack">
        <FormField label={t("bcc")} disabled={locked}>
        {#snippet children(control)}<Input {...control} bind:value={current.bcc} oninput={() => {edited();recipientEdited="bcc";}} maxlength={512}/>{/snippet}
    </FormField>
        {#if contactPickerAvailable && client.contactMail && !locked}
            <ContactRecipients api={client.contactMail} {t} value={current.bcc} {mobile} active={recipientEdited==="bcc"}
                change={(value)=>{if(draft)draft.bcc=value;recipientEdited=undefined;edited();}} />
        {/if}
    </div>
{/snippet}
