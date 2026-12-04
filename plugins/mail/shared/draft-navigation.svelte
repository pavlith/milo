<script lang="ts">
    import { onMount, untrack } from "svelte";
    import EmptyState from "@milo-platform/view/empty-state.svelte";
    import ListItem from "@milo-platform/view/list-item.svelte";
    import ListView from "@milo-platform/view/list-view.svelte";
    import { paged } from "@milo-platform/view/paged.svelte";
    import type { Locale, MailClient } from "./client";
    import { translator } from "./i18n";
    import { observeStatus } from "./status.svelte";
    import Button from "@milo-platform/extension-ui/ui/button.svelte";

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
    {#if openFailed}<p class="mail-error" role="alert">{t("draftOpenFailed")}</p>{/if}
    {#if open}
        {#if drafts.loading && !drafts.items.length}
            <EmptyState class="mail-muted" role="status" message={t("loading")} />
        {:else if drafts.failed}
            <p class="mail-error" role="alert">{t("draftListFailed")}</p>
        {:else if drafts.loaded && !drafts.items.length}
            <EmptyState class="mail-muted" message={t("draftEmpty")} />
        {/if}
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
        {#if drafts.next}<Button disabled={drafts.loading} onclick={drafts.more}>{t("draftMore")}</Button>{/if}
        {#if drafts.failed}<Button onclick={() => drafts.refresh()}>{t("retry")}</Button>{/if}
    {/if}
</div>
