<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { observeStatus } from "./status.svelte";
    import type { Locale, MailClient, Message } from "./client";
    import { dateFormatter, jobLabel, translator } from "./i18n";
    import { latestRequest } from "./pagination";
    import Button from "./button.svelte";
    import Avatar from "../../../sdk/typescript/ui/avatar.svelte";
    import Star from "./star-icon.svelte";
    import { senderParts, senderInitials } from "./presentation";

    let {
        client,
        resource,
        locale,
        mobile = false,
        onLoaded,
    }: {
        client: MailClient;
        resource?: string;
        locale: Locale;
        mobile?: boolean;
        onLoaded?: (message: Message) => void;
    } = $props();

    let t = $derived(translator(locale));
    let date = $derived(dateFormatter(locale));
    let message = $state.raw<Message>();
    let failed = $state(false);
    let actionError = $state<"seenFailed" | "favoriteFailed">();
    let autoWanted = $state(false);
    let disposed = false;
    let loading = false;
    let autoAttempted = false;
    const job = observeStatus(untrack(() => client), () => {
        if (message && !loading) void load(false);
    });
    let ownJob = $derived(job.lastStarted && job.current?.id === job.lastStarted && (job.current.kind === "seen" || job.current.kind === "favorite") ? job.current : undefined);
    let sender = $derived(senderParts(message?.From ?? ""));
    let body = $state<HTMLParagraphElement>();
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
        if (autoWanted && message && !job.busy && job.current && !job.unavailable) {
            autoWanted = false;
            if (message.Unread) untrack(() => void mark(false));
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
                onLoaded?.(result);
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
        return () => { disposed = true; request.invalidate(); };
    });
</script>

<div class={["mail-ui mail-reading", mobile && "mail-touch"]}>
    {#if message}
        <div class="mail-reader-toolbar">
            <Button variant="ghost" size="icon" class={message.Flagged ? "mail-starred" : ""} title={t(message.Flagged ? "favoriteRemove" : "favoriteAdd")} aria-label={t(message.Flagged ? "favoriteRemove" : "favoriteAdd")} aria-pressed={!!message.Flagged} disabled={job.busy} onclick={favorite}><Star filled={!!message.Flagged} /></Button>
            <Button variant="ghost" disabled={job.busy} onclick={() => mark(!message!.Unread)}>{t(message.Unread ? "markRead" : "markUnread")}</Button>
            <Button variant="ghost" onclick={() => selectText(senderText)} disabled={!message.From}>{t("selectSender")}</Button>
            <Button variant="ghost" onclick={() => selectText(body)} disabled={!message.TextBody}>{t("selectText")}</Button>
        </div>
        {#if actionError || ownJob?.state === "failed"}
            <p class="mail-chrome mail-error" role="alert">{t(actionError ?? jobLabel(ownJob))}</p>
        {:else if job.pending === "seen" || job.pending === "favorite" || ownJob?.state === "running"}
            <p class="mail-chrome mail-muted" role="status">{t((job.pending ?? ownJob?.kind) === "favorite" ? "favoriteRunning" : "seenRunning")}</p>
        {:else if autoWanted && job.unavailable}
            <p class="mail-chrome mail-error" role="alert">{t("statusFailed")}</p>
        {/if}
        {#if failed}
            <div class="mail-chrome mail-flex">
                <p class="mail-error" role="alert">{t("messageFailed")}</p>
                <Button onclick={() => load(false)}>{t("retry")}</Button>
            </div>
        {/if}
        <article>
            <header>
                <h1>{message.Subject || t("noSubject")}</h1>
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
            </header>
            <p bind:this={body} class="mail-body">{message.TextBody || t("emptyBody")}</p>
        </article>
    {:else if failed}
        <div class="mail-chrome mail-stack">
            <p class="mail-error" role="alert">{t("messageFailed")}</p>
            <div><Button onclick={() => load()}>{t("retry")}</Button></div>
        </div>
    {:else}
        <p class="mail-chrome mail-muted" role="status">{t("loading")}</p>
    {/if}
</div>
