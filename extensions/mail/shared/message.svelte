<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { observeStatus } from "./status.svelte";
    import { jobLabel } from "./i18n";
    import type { Locale, MailClient, Message } from "./client";
    import { dateFormatter, translator } from "./i18n";
    import { latestRequest } from "./pagination";
    import Button from "./button.svelte";
    import Avatar from "../../../sdk/typescript/ui/avatar.svelte";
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
    let seenError = $state(false);
    let disposed = false;
    let loading = false;
    let autoAttempted = false;
    const job = observeStatus(untrack(() => client), () => {
        if (message && !loading) void load(false);
    });
    let ownJob = $derived(job.lastStarted && job.current?.id === job.lastStarted && job.current.kind === "seen" ? job.current : undefined);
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
        seenError = false;
        const ok = await job.start("seen", { folderId: message.FolderID, ids: JSON.stringify([message.ID]), unread: String(unread) });
        if (!disposed && !ok) seenError = true;
    }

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
                    if (result.Unread) void mark(false);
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
            <Button variant="ghost" disabled={job.busy} onclick={() => mark(!message!.Unread)}>{t(message.Unread ? "markRead" : "markUnread")}</Button>
            <Button variant="ghost" onclick={() => selectText(senderText)} disabled={!message.From}>{t("selectSender")}</Button>
            <Button variant="ghost" onclick={() => selectText(body)} disabled={!message.TextBody}>{t("selectText")}</Button>
        </div>
        {#if seenError || ownJob?.state === "failed"}
            <p class="mail-chrome mail-error" role="alert">{t(seenError ? "seenFailed" : jobLabel(ownJob))}</p>
        {:else if job.pending === "seen" || ownJob?.state === "running"}
            <p class="mail-chrome mail-muted" role="status">{t("seenRunning")}</p>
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
