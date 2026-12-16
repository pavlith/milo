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
    import { NavigationItem, SidebarMenu, SidebarSection, SidebarFeedback } from "@milo-platform/ui/sidebar/navigation";
    import FileText from "@lucide/svelte/icons/file-text";

    let { client, locale, mobile = false, activeDraft, refreshVersion, open = $bindable(false) }: {
        client: MailClient; locale: Locale; mobile?: boolean; activeDraft?: string; refreshVersion?: number; open?: boolean;
    } = $props();
    let t = $derived(translator(locale));
    let openFailed = $state(false);
    const controls = $props.id();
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

    $effect(() => {
        if (activeDraft && !mobile) untrack(() => { if (!open) toggleDrafts(); });
    });

    $effect(() => {
        const expanded = open;
        refreshVersion;
        untrack(() => { if (expanded) void drafts.refresh(); else drafts.invalidate(true); });
    });

    function toggleDrafts() { open = !open; }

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

{#snippet status()}
    <PageStatus page={drafts} class={mobile ? (drafts.failed ? "mail-error" : "mail-muted") : "sidebar-feedback"}
        loading={t("loading")} failed={t("draftListFailed")} empty={t("draftEmpty")}>
        {#snippet retry()}<Button variant="outline" size={mobile ? "default" : "xs"} onclick={drafts.retry}>{t("retry")}</Button>{/snippet}
    </PageStatus>
{/snippet}

{#if mobile}
    <div class="mail-draft-navigation mail-stack">
        <Button variant="primary" onclick={() => launch()}>+ {t("compose")}</Button>
        <button type="button" class="mail-sidebar-link" aria-expanded={open} onclick={toggleDrafts}>{t("drafts")}</button>
        {#if openFailed}<ErrorState class="mail-error" message={t("draftOpenFailed")} />{/if}
        {#if open}
            {@render status()}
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
{:else}
    <SidebarSection label={t("drafts")} expanded={open} {controls} lazy toggle={toggleDrafts}>
        {#snippet children()}
            {@render status()}
            {#if drafts.items.length}
                <SidebarMenu>
                    {#each drafts.items as draft (draft.id)}
                        {@const state = t(draft.state === "sent" ? "sentLocal" : draft.state === "sending" ? "sending" : draft.state === "uncertain" ? "uncertain" : "draft")}
                        <li>
                            <NavigationItem label={draft.subject || t("noSubject")} selected={activeDraft === draft.id} onclick={() => launch(draft.id)}>
                                {#snippet icon()}<FileText aria-hidden="true" />{/snippet}
                                {#snippet badge()}<span title={state}>{state}</span>{/snippet}
                            </NavigationItem>
                        </li>
                    {/each}
                </SidebarMenu>
            {/if}
            {#if drafts.next}<SidebarFeedback state="more" message={t("draftMore")} disabled={drafts.loading} more={drafts.more} />{/if}
        {/snippet}
    </SidebarSection>
    {#if openFailed}<SidebarFeedback state="error" message={t("draftOpenFailed")} />{/if}
{/if}
