<script lang="ts">
    import { onMount } from "svelte";
    import { SidebarMenu, NavigationItem, SidebarFeedback } from "@milo-platform/ui/sidebar/navigation";
    import { Input } from "@milo-platform/ui/input";
    import { Button } from "@milo-platform/ui/button";
    import Table from "@lucide/svelte/icons/table";
    import type { CollectionClient } from "./collections";
    import type { Summary } from "./client";
    import { translator, type Locale } from "./i18n";
    let { client, locale, active, onDataChanged, onRefresh }: {
        client: CollectionClient; locale: Locale; active?: string;
        onDataChanged: (refresh: () => void) => () => void;
        onRefresh: (refresh: () => void | Promise<void>) => () => void;
    } = $props();
    let t = $derived(translator(locale));
    let search = $state("");
    let applied = "";
    let items = $state.raw<Summary[]>([]);
    let next = $state("");
    let busy = $state(false);
    let failed = $state(false);
    let scope: AbortController | undefined;
    async function load(more = false) {
        scope?.abort();
        const request = new AbortController();
        scope = request;
        if (!more) { applied = search.trim(); items = []; next = ""; }
        busy = true; failed = false;
        try {
            const page = await client.list(applied, more ? next : "", request.signal);
            if (request.signal.aborted) return;
            const unique = new Map((more ? items : []).map(item => [item.id, item]));
            for (const item of page.items) unique.set(item.id, item);
            items = [...unique.values()]; next = page.next;
        } catch { if (!request.signal.aborted) failed = true; }
        finally { if (scope === request) busy = false; }
    }
    async function open(id: string) {
        try { await client.open(id); } catch { failed = true; }
    }
    onMount(() => {
        void load();
        const stop = onDataChanged(() => { void load(); });
        const refresh = onRefresh(() => load());
        return () => { scope?.abort(); stop(); refresh(); };
    });
</script>
<section aria-label={t("collections")} aria-busy={busy}>
    <div class="heading"><strong>{t("collections")}</strong></div>
    <div class="search">
        <Input aria-label={t("collectionSearch")} placeholder={t("collectionSearch")} bind:value={search} maxlength={192} />
        <Button size="sm" onclick={() => load()}>{t("find")}</Button>
    </div>
    {#if busy}<SidebarFeedback state="loading" message={t("loading")} />
    {:else if failed}<SidebarFeedback state="error" message={t("collectionFailed")} retry={() => load()} retryLabel={t("retry")} />
    {:else if !items.length}<SidebarFeedback state="empty" message={t("collectionEmpty")} />{/if}
    <SidebarMenu>
        {#each items as item (item.id)}
            <li><NavigationItem label={item.title} selected={active === item.id || active === "new:" + item.id} onclick={() => open(item.id)}>
                {#snippet icon()}<Table aria-hidden="true" />{/snippet}
            </NavigationItem></li>
        {/each}
    </SidebarMenu>
    {#if next}<Button size="sm" variant="ghost" disabled={busy} onclick={() => load(true)}>{t("more")}</Button>{/if}
</section>
<style>
    .heading, .search { padding: var(--milo-space-2); }
    .search { display: flex; gap: var(--milo-space-2); min-width: 0; }
</style>
