<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { latestRequest } from "@milo-platform/view/pagination";
    import type { MailClient, Locale, ThreadPage, ThreadMember } from "./client";
    import { dateFormatter, translator } from "./i18n";

    let {client, resource, locale, revision, currentID}: {
        client: MailClient; resource: string; locale: Locale; revision: number; currentID: number;
    } = $props();

    let t = $derived(translator(locale));
    let date = $derived(dateFormatter(locale, true));
    let page = $state.raw<ThreadPage>();
    let cursor = $state(0);
    let loading = $state(false);
    let failed = $state(false);
    let expanded = $state(false);
    const requests = latestRequest();

    async function read(target: string, before: number, transport: MailClient, signal: AbortSignal) {
        const current = requests.begin();
        loading = true;
        failed = false;
        try {
            const result = await transport.thread(target,before,signal);
            if (current() && !signal.aborted) {
                page = result;
                cursor = before;
            }
        } catch {
            if (current() && !signal.aborted) failed = true;
        } finally {
            if (current() && !signal.aborted) loading = false;
        }
    }

    // One refresh per backend revision, with request invalidation when
    // the anchor changes. Start from the first page after a cache change.
    let lifetime: AbortController | undefined;
    $effect(() => {
        const target = resource;
        const transport = client;
        void revision;
        const controller = new AbortController();
        lifetime = controller;
        void read(target,0,transport,controller.signal);
        return () => {
            controller.abort();
            requests.invalidate();
        };
    });
    function navigate(before: number) {
        if (!lifetime || loading) return;
        void read(resource,before,client,lifetime.signal);
    }
    async function open(member: ThreadMember) {
        try {
            if (!(await client.openMessage(member))) failed = true;
        } catch { failed = true; }
    }
</script>

{#if page && (page.Count > 1 || page.Partial)}
    <section class="mail-chrome mail-stack" aria-label={t("conversation")}>
        <div class="mail-flex mail-html-controls">
            <Button variant="ghost" onclick={() => expanded = !expanded} aria-expanded={expanded}>
                {t("conversation")} · {page.Count}{page.Partial ? "+" : ""}
            </Button>
            <span class="mail-muted">{t("threadUnread")}: {page.Unread}</span>
        </div>
        {#if expanded}
            {#if page.Partial}<InlineStatus message={t("threadPartial")} />{/if}
            {#each page.Messages as member (member.ID)}
                <div class="mail-flex mail-html-controls">
                    <Button variant="ghost" disabled={member.ID === currentID} onclick={() => open(member)}>
                        {member.Unread ? "• " : ""}{member.Subject || t("noSubject")}
                    </Button>
                    <span class="mail-muted">{member.From || t("unknownSender")} · {member.FolderName} · {date(member.ReceivedAt)}</span>
                </div>
            {/each}
            <div class="mail-flex mail-html-controls">
                {#if cursor}<Button variant="outline" disabled={loading} onclick={() => navigate(0)}>{t("threadLatest")}</Button>{/if}
                {#if page.NextBeforeID}<Button variant="outline" disabled={loading} onclick={() => navigate(page!.NextBeforeID)}>{t("threadOlder")}</Button>{/if}
            </div>
        {/if}
    </section>
{/if}
{#if failed}
    <div class="mail-chrome mail-flex mail-html-controls">
        <InlineStatus message={t("threadFailed")} />
        <Button variant="outline" disabled={loading} onclick={() => navigate(0)}>{t("retry")}</Button>
    </div>
{/if}
