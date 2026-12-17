<script lang="ts">
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { FormField } from "@milo-platform/ui/form-field";
    import { ContentHeader } from "@milo-platform/ui/section";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { Select } from "@milo-platform/ui/select";
    import { onMount, untrack } from "svelte";
    import { observeStatus } from "./status.svelte";
    import { blankDraft, draftArgs, newDraftId, type Folder, type Locale, type MailClient, type Message, type ContentStatus, type Attachment, embedInlinePreviews } from "./client";
    import { dateFormatter, folderLabel, jobLabel, translator } from "./i18n";
    import { latestRequest } from "@milo-platform/view/pagination";
    import { Button } from "@milo-platform/ui/button";
    import { Avatar } from "@milo-platform/ui/avatar";
    import Star from "./star-icon.svelte";
    import Conversation from "./conversation.svelte";
    import { senderParts, senderInitials } from "./presentation";

    let {
        client,
        resource,
        locale,
        mobile = false,
        onLoaded,
        onDataChanged,
    }: {
        client: MailClient;
        resource?: string;
        locale: Locale;
        mobile?: boolean;
        onDataChanged?: () => void;
        onLoaded?: (message: Message) => void;
    } = $props();

    let t = $derived(translator(locale));
    let date = $derived(dateFormatter(locale));
    let message = $state.raw<Message>();
    let failed = $state(false);
    let actionError = $state<"seenFailed" | "favoriteFailed" | "moveFailed" | "moveLoadFailed" | "draftOpenFailed" | "draftQuoteTooLong">();
    let moving = $state(false);
    let moved = $state(false);
    let destinations = $state.raw<Folder[]>([]);
    let destination = $state("");
    let nextDestination = $state("");
    let destinationAccount = "";
    let loadingDestinations = $state(false);
    const moveRequest = latestRequest();
    let autoWanted = $state(false);
    let disposed = false;
    const contentLifetime = new AbortController();
    let content = $state.raw<ContentStatus>();
    let inlinePreviews = $state.raw<Record<string, string>>({});
    let missingInline = $derived((message?.InlineImages ?? []).filter(section => !inlinePreviews[section]));
    let contentError = $state(false);
    let exporting = $state(false);
    async function prepare(section?: string) {
        if (!message || job.busy || disposed) return;
        contentError = false;
        const args: Record<string,string> = {folderId:message.FolderID,id:String(message.ID)};
        if (section) args.section=section;
        if (!await job.start(section ? "attachment" : "hydrate",args) && !disposed) contentError=true;
    }
    async function saveAttachment(item: Attachment) {
        if (!resource || exporting || disposed) return;
        exporting=true;
        contentError=false;
        try { await client.saveAttachment(resource,item,contentLifetime.signal); }
        catch { if (!disposed) contentError=true; }
        finally { exporting=false; }
    }
    let loading = false;
    let autoAttempted = false;
    const job = observeStatus(untrack(() => client), () => {
        if (message && !loading && !moved && !(job.current?.kind === "move" && job.current.id === job.lastStarted)) void load(false);
    });
    let contentJob = $derived(job.lastStarted && job.current?.id === job.lastStarted &&
        (job.current.kind === "hydrate" || job.current.kind === "attachment") ? job.current : undefined);
    let ownJob = $derived(job.lastStarted && job.current?.id === job.lastStarted && (job.current.kind === "seen" || job.current.kind === "favorite" || job.current.kind === "move") ? job.current : undefined);
    let reported: string | undefined;
    $effect(() => {
        if (ownJob?.state === "done" && ownJob.id && ownJob.id !== reported) {
            reported = ownJob.id;
            onDataChanged?.();
        }
    });
    let sender = $derived(senderParts(message?.From ?? ""));
    let body = $state<HTMLParagraphElement>();
    let plainText = $state(false);
    let showHTML = $derived(!!message?.HTMLBody && !plainText);
    // Only the backend's allowlisted fragment reaches srcdoc. The static
    // policy is a second boundary; the sandbox grants no capabilities.
    let htmlDocument = $derived(`<!doctype html><html><head><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'none'; style-src 'unsafe-inline'; img-src data:; font-src 'none'; connect-src 'none'; frame-src 'none'; object-src 'none'; form-action 'none'; base-uri 'none'"><meta name="referrer" content="no-referrer"><style>html{color-scheme:light dark}body{font:15px/1.6 system-ui,sans-serif;margin:12px;overflow-wrap:anywhere}img{max-width:100%;height:auto}table{max-width:100%;border-collapse:collapse}td,th{padding:4px;vertical-align:top}pre{white-space:pre-wrap}blockquote{margin-inline:0;padding-inline-start:12px;border-inline-start:2px solid GrayText}</style></head><body>${embedInlinePreviews(message?.HTMLBody ?? "", message?.InlineImages ?? [], inlinePreviews)}</body></html>`);
    let senderText = $state<HTMLElement>();

    function selectText(element: HTMLElement | undefined) {
        if (!element) return;
        const selection = window.getSelection();
        if (!selection) return;
        const range = document.createRange();
        range.selectNodeContents(element);
        selection.removeAllRanges();
        selection.addRange(range);
    }
    const request = latestRequest();

    async function mark(unread: boolean) {
        if (!message || disposed) return;
        autoWanted = false;
        actionError = undefined;
        const ok = await job.start("seen", { folderId: message.FolderID, ids: JSON.stringify([message.ID]), unread: String(unread) });
        if (!disposed && !ok) actionError = "seenFailed";
    }

    async function favorite() {
        if (!message || disposed) return;
        actionError = undefined;
        const ok = await job.start("favorite", { folderId: message.FolderID, ids: JSON.stringify([message.ID]), favorite: String(!message.Flagged) });
        if (!disposed && !ok) actionError = "favoriteFailed";
    }

    $effect(() => {
        // If a sync is running, defer the first automatic read until the job
        // slot is free. Never start a second automatic mark for this mount.
        if (autoWanted && message && !failed && !moved && !job.busy && job.current && !job.unavailable) {
            autoWanted = false;
            if (message.Unread) untrack(() => void mark(false));
        }
    });

    let composing = $state(false);
    let contactAvailable = $state(false);
    let contactFound = $state<boolean>();
    let contactBusy = $state(false);
    let contactFailed = $state(false);

    $effect(() => {
        const address = sender.address;
        const api = client.contactMail;
        contactFound = undefined;
        contactAvailable = false;
        if (!api || !address.includes("@")) return;
        let current = true;
        void api.available("find").then(async (available) => {
            if (!available || !current) return;
            const matches = await api.find(address);
            if (current) {
                contactFound = matches.length > 0;
                contactAvailable = true;
            }
        }).catch(() => {});
        return () => { current = false; };
    });

    async function openContact() {
        const api = client.contactMail;
        if (!api || contactBusy) return;
        contactFailed = false;
        contactBusy = true;
        const { address, name } = sender;
        try {
            const opened = contactFound ? await api.open(address) : await api.add(name, address);
            if (!opened) throw new Error("Contact unavailable");
            contactFound = true;
        } catch { if (!disposed) contactFailed = true; }
        finally { contactBusy = false; }
    }
    async function composeResponse(forward: boolean) {
        if(!message || disposed || composing) return;
        composing=true;
        actionError=undefined;
        try {
            const source=await client.folder(message.FolderID);
            if(!source?.accountId || !source.remote) throw new Error("account unavailable");
            const draft=blankDraft(newDraftId(),source.accountId);
            draft.to=forward ? "" : senderParts(message.From).address;
            const subject=(message.Subject || t("noSubject")).replace(/[\u0000-\u001f\u007f]/g," ");
            draft.subject=(forward ? "Fwd: " : /^re:/i.test(subject) ? "" : "Re: ")+subject;
            draft.body="\n\n"+message.TextBody.split(/\r?\n/).map(line=>"> "+line).join("\n");
            try{draftArgs(draft);}catch{actionError="draftQuoteTooLong";return;}
            await client.saveDraft(draft);
            await client.openDraft(draft.id);
        }catch{if(!disposed)actionError="draftOpenFailed";}
        finally{composing=false;}
    }

    async function chooseDestination(more = false) {
        if (!message || loadingDestinations || moved) return;
        const current = moveRequest.begin();
        moving = true;
        loadingDestinations = true;
        actionError = undefined;
        try {
            if (!more) {
                destinations = [];
                destination = "";
                nextDestination = "";
                const source = await client.folder(message.FolderID);
                if (!source?.accountId) throw new Error("source unavailable");
                if (!current()) return;
                destinationAccount = source.accountId;
            }
            const page = await client.folders(destinationAccount, more ? nextDestination : "");
            if (!current()) return;
            destinations = [...destinations, ...page.folders.filter((folder) => folder.id !== message!.FolderID)];
            nextDestination = page.next;
        } catch {
            if (current()) actionError = "moveLoadFailed";
        } finally {
            if (current()) loadingDestinations = false;
        }
    }

    function cancelMove() {
        moveRequest.invalidate();
        moving = false;
        loadingDestinations = false;
        actionError = undefined;
    }

    async function move() {
        if (!message || !destinations.some((item) => item.id === destination) || disposed || moved) return;
        autoWanted = false;
        actionError = undefined;
        const ok = await job.start("move", { folderId: message.FolderID, id: String(message.ID), destination });
        if (!disposed && !ok) actionError = "moveFailed";
    }

    $effect(() => {
        if (ownJob?.kind === "move" && ownJob.state === "done") {
            moved = true;
            moving = false;
            autoWanted = false;
            failed = false;
        }
    });

    async function load(auto = true) {
        const current = request.begin();
        failed = false;
        loading = true;
        try {
            const result = await client.message(resource);
            if (current()) {
                message = result;
                inlinePreviews = {};
                onLoaded?.(result);
                try {
                    const status = await client.contentStatus(resource, contentLifetime.signal);
                    if (current()) content=status;
                } catch { if (current()) content=undefined; }
                const previews: Record<string,string> = {};
                for (const section of (result.InlineImages ?? []).slice(0,4)) {
                    if (!current()) return;
                    try {
                        const data = await client.inlineImage(resource, section, contentLifetime.signal);
                        if (data) previews[section] = data;
                    } catch { /* Missing or invalid inline cache leaves a blocked placeholder. */ }
                }
                if (!current()) return;
                inlinePreviews = previews;
                // Only on the first successful open, not on revision refresh or
                // after the user deliberately marks this open message unread.
                if (auto && !autoAttempted) {
                    autoAttempted = true;
                    autoWanted = result.Unread;
                }
            }
        } catch {
            if (current()) failed = true;
        } finally {
            if (current()) loading = false;
        }
    }

    onMount(() => {
        void load();
        return () => { disposed = true; contentLifetime.abort(); request.invalidate(); moveRequest.invalidate(); };
    });
</script>

<div class={["mail-ui milo-form mail-reading", mobile && "mail-touch"]}>
    {#if message}
        {#if mobile}
            <Toolbar class="mail-reader-toolbar" aria-label={t("messageActions")}>{@render messageActions(message)}</Toolbar>
        {:else}
            <div class="mail-reader-toolbar">
                <ContentHeader label={t("messageActions")}>
                    {#snippet actions()}{@render messageActions(message!)}{/snippet}
                </ContentHeader>
            </div>
        {/if}
        {#if contactFailed}<ErrorState class="mail-chrome mail-error" message={t("contactsUnavailable")} />{/if}
        {#if moving && !moved}
            <div class="mail-chrome mail-stack mail-move-picker">
                <FormField label={t("moveChoose")} disabled={loadingDestinations || job.busy}>
                    {#snippet children(control)}<Select {...control} bind:value={destination}>
                        <option value="">{t("moveChoose")}</option>
                        {#each destinations as item (item.id)}
                            <option value={item.id}>{item.role === "trash" ? t("moveToTrash") : item.role === "archive" ? t("moveToArchive") : folderLabel(t,item)}</option>
                        {/each}
                    </Select>{/snippet}
                </FormField>
                {#if !loadingDestinations && !destinations.length && !nextDestination}<p class="mail-muted">{t("moveNoFolders")}</p>{/if}
                <div class="mail-flex">
                    {#if nextDestination}<Button variant="outline" disabled={loadingDestinations || job.busy} onclick={() => chooseDestination(true)}>{t("moreFolders")}</Button>{/if}
                    <Button variant="outline" disabled={!destination || job.busy || loadingDestinations} onclick={move}>{t("moveConfirm")}</Button>
                    <Button variant="ghost" disabled={job.busy} onclick={cancelMove}>{t("moveCancel")}</Button>
                </div>
            </div>
        {/if}
        {#if moved}
            <InlineStatus class="mail-chrome mail-muted" message={t("moveDone")} />
        {:else if actionError || ownJob?.state === "failed"}
            <ErrorState class="mail-chrome mail-error" message={t(actionError ?? jobLabel(ownJob))} />
        {:else if job.pending === "seen" || job.pending === "favorite" || job.pending === "move" || ownJob?.state === "running"}
            <InlineStatus class="mail-chrome mail-muted" message={t((job.pending ?? ownJob?.kind) === "move" ? "moveRunning" : (job.pending ?? ownJob?.kind) === "favorite" ? "favoriteRunning" : "seenRunning")} />
        {:else if autoWanted && job.unavailable}
            <ErrorState class="mail-chrome mail-error" message={t("statusFailed")} />
        {/if}
        {#if failed}
            <div class="mail-chrome mail-flex">
                <ErrorState class="mail-error" message={t("messageFailed")} />
                <Button variant="outline" onclick={() => load(false)}>{t("retry")}</Button>
            </div>
        {/if}
        <article>
            {#if mobile}
                <header>
                    <h1>{message.Subject || t("noSubject")}</h1>
                    {@render messageMetadata(message)}
                </header>
            {:else}
                <ContentHeader label={t("metadata.message")}>
                    {#snippet summary()}{@render messageMetadata(message!)}{/snippet}
                </ContentHeader>
            {/if}
            {#if resource && !moved && !failed}
                <Conversation {client} {resource} {locale} revision={job.current?.revision ?? 0} currentID={message.ID} />
            {/if}
            {#if content?.remote && !content.hydrated}
                <div class="mail-chrome mail-flex">
                    <Button variant="outline" disabled={job.busy || moved || failed} onclick={() => prepare()}>{t("loadContent")}</Button>
                </div>
            {/if}
            {#if contentError || contentJob?.state === "failed"}
                <ErrorState class="mail-chrome mail-error" message={t(contentError ? "contentFailed" : jobLabel(contentJob))} />
            {:else if contentJob?.state === "running"}
                <div class="mail-chrome mail-flex"><InlineStatus message={t("contentRunning")} />
                    <Button variant="ghost" onclick={() => job.cancel()}>{t("cancelSync")}</Button>
                </div>
            {/if}
            {#if content?.attachments.length}
                <div class="mail-chrome mail-stack">
                    <strong>{t("attachments")}</strong>
                    {#each content.attachments as item (item.section)}
                        <div class="mail-flex mail-html-controls">
                            <span>{item.name}</span>
                            <span class="mail-muted">{Math.ceil((item.digest ? item.size ?? 0 : item.encodedSize)/1024)} KiB</span>
                            {#if item.digest && client.canSaveAttachment}
                                <Button variant="outline" disabled={exporting || moved || failed} onclick={() => saveAttachment(item)}>{t("saveAttachment")}</Button>
                            {:else if !item.digest}
                                <Button variant="outline" disabled={!content.remote || job.busy || moved || failed} onclick={() => prepare(item.section)}>{t("prepareAttachment")}</Button>
                            {:else}
                                <span class="mail-muted">{t("attachmentCached")}</span>
                            {/if}
                        </div>
                    {/each}
                </div>
            {/if}
            {#if message.HTMLBody}
                <div class="mail-chrome mail-flex mail-html-controls">
                    <Button variant="outline" onclick={() => plainText = !plainText}>{t(showHTML ? "plainTextView" : "formattedView")}</Button>
                    {#if message.BlockedImages || message.DisabledLinks}<span class="mail-muted">{t("htmlResourcesBlocked")}</span>{/if}
                </div>
                {#if missingInline.length && showHTML}
                    <div class="mail-chrome mail-flex mail-html-controls">
                        {#each missingInline as section (section)}
                            <Button variant="outline" disabled={!content?.remote || job.busy || moved || failed} onclick={() => prepare(section)}>{t("loadInlineImage")} {section}</Button>
                        {/each}
                    </div>
                {/if}
            {/if}
            {#if message.BodyPartial}<p class="mail-chrome mail-muted">{t("partialMessageBody")}</p>{/if}
            {#if showHTML}
                <iframe class="mail-html-frame" title={t("formattedView")} sandbox="" referrerpolicy="no-referrer" srcdoc={htmlDocument}></iframe>
            {:else}
                <p bind:this={body} class="mail-body">{message.TextBody || t("emptyBody")}</p>
            {/if}
        </article>
    {:else if failed}
        <div class="mail-chrome mail-stack">
            <ErrorState class="mail-error" message={t("messageFailed")} />
            <div><Button variant="outline" onclick={() => load()}>{t("retry")}</Button></div>
        </div>
    {:else}
        <LoadingState class="mail-chrome mail-muted" message={t("loading")} />
    {/if}
</div>

{#snippet messageActions(message: Message)}
    <Button variant="ghost" size="icon" class={message.Flagged ? "mail-starred" : ""} title={t(message.Flagged ? "favoriteRemove" : "favoriteAdd")} aria-label={t(message.Flagged ? "favoriteRemove" : "favoriteAdd")} aria-pressed={!!message.Flagged} disabled={job.busy || moved || failed} onclick={favorite}><Star filled={!!message.Flagged} /></Button>
    <Button variant="ghost" disabled={job.busy || moved || failed} onclick={() => mark(!message!.Unread)}>{t(message.Unread ? "markRead" : "markUnread")}</Button>
    <Button variant="ghost" disabled={moved||failed||composing} onclick={()=>composeResponse(false)}>{t("reply")}</Button>
    <Button variant="ghost" disabled={moved||failed||composing} onclick={()=>composeResponse(true)}>{t("forward")}</Button>
    <Button variant="ghost" disabled={job.busy || moved || failed} onclick={() => chooseDestination()}>{t("move")}</Button>
    {#if contactAvailable}
        <Button variant="ghost" disabled={contactBusy} onclick={openContact}>{t(contactFound ? "openContact" : "addContact")}</Button>
    {/if}
    <Button variant="ghost" onclick={() => selectText(senderText)} disabled={!message.From}>{t("selectSender")}</Button>
    <Button variant="ghost" onclick={() => selectText(body)} disabled={!message.TextBody || showHTML}>{t("selectText")}</Button>
{/snippet}

{#snippet messageMetadata(message: Message)}
    <div class="mail-reader-meta">
        <Avatar initials={senderInitials(message.From)} />
        <div class="mail-reader-sender">
            {#if sender.name && sender.address}
                <span class="mail-reader-name">{sender.name}</span>
                <span bind:this={senderText} class="mail-muted">{sender.address}</span>
            {:else}
                <span bind:this={senderText} class="mail-reader-name">{sender.name || sender.address || t("unknownSender")}</span>
            {/if}
        </div>
        {#if message.ReceivedAt}
            <time class="mail-muted" datetime={new Date(message.ReceivedAt * 1000).toISOString()}>
                {date(message.ReceivedAt)}
            </time>
        {/if}
    </div>
{/snippet}
