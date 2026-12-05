<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { PageStatus } from "@milo-platform/view/page-status";
    import { ListItem, ListView } from "@milo-platform/view/list";
    import { paged } from "@milo-platform/view/pagination";
    import type { Locale, MailClient } from "./client";
    import { translator } from "./i18n";
    import { observeStatus } from "./status.svelte";
    import { Button } from "@milo-platform/ui/button";

    let { client, locale, mobile = false }: { client: MailClient; locale: Locale; mobile?: boolean } = $props();
    let t = $derived(translator(locale));
    let open = $state(false);
    let openFailed = $state(false);
    const pageSize = 20;
    const drafts = paged(
        async (after, signal) => {
            const page = await client.drafts(after, signal);
            return { items: page.slice(0, pageSize), next: page.length > pageSize ? page[pageSize - 1].id : "" };
        },
        "",
        (draft) => draft.id
    );

    observeStatus(untrack(() => client), () => {
        if (open) void drafts.refresh();
    });
    onMount(() => () => drafts.invalidate());

    function toggleDrafts() {
        open = !open;
        if (open) void drafts.refresh();
        else drafts.invalidate(true);
    }

    async function launch(id?: string) {
        openFailed = false;
        try {
            if (id) await client.openDraft(id);
            else await client.newDraft();
        } catch {
            openFailed = true;
        }
    }
</script>

<div class={["mail-draft-navigation", mobile && "mail-stack"]}>
    <Button variant="primary" onclick={() => launch()}>+ {t("compose")}</Button>
    <button type="button" class="mail-sidebar-link" aria-expanded={open} onclick={toggleDrafts}>{t("drafts")}</button>
    {#if openFailed}<ErrorState class="mail-error" message={t("draftOpenFailed")} />{/if}
    {#if open}
        <PageStatus page={drafts} class={drafts.failed ? "mail-error" : "mail-muted"} loading={t("loading")} failed={t("draftListFailed")} empty={t("draftEmpty")}>
            {#snippet retry()}<Button variant="outline" onclick={drafts.retry}>{t("retry")}</Button>{/snippet}
        </PageStatus>
        {#if drafts.items.length}
            <ListView class="mail-draft-list" items={drafts.items} keyOf={(draft) => draft.id}>
                {#snippet row(draft)}
                    {@const subject = draft.subject || t("noSubject")}
                    <ListItem>
                        <button type="button" class="mail-folder mail-draft-item" onclick={() => launch(draft.id)} title={subject}>
                            <span class="mail-clip">{subject}</span>
                            <span class="mail-muted">{t(draft.state === "sent" ? "sentLocal" : draft.state === "sending" ? "sending" : draft.state === "uncertain" ? "uncertain" : "draft")}</span>
                        </button>
                    </ListItem>
                {/snippet}
            </ListView>
        {/if}
        {#if drafts.next}<Button variant="outline" disabled={drafts.loading} onclick={drafts.more}>{t("draftMore")}</Button>{/if}
    {/if}
</div>
