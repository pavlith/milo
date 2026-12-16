<script lang="ts">
    import { onMount } from "svelte";
    import { PrimarySidebar, SidebarMenu, NavigationItem, SidebarFeedback } from "@milo-platform/ui/sidebar/navigation";
    import { Input } from "@milo-platform/ui/input";
    import { Button } from "@milo-platform/ui/button";
    import FileText from "@lucide/svelte/icons/file-text";
    import { translator, type Locale } from "./i18n";
    import type { DocumentClient, Summary } from "./client";
    import type { CollectionClient } from "./collections";
    import CollectionNavigation from "./collection-navigation.svelte";

    let { client, collections, locale, active, activeCollection, onDataChanged, onRefresh }: {
        client: DocumentClient; collections: CollectionClient; locale: Locale; active?: string; activeCollection?: string;
        onDataChanged: (refresh: () => void) => () => void;
        onRefresh: (refresh: () => void | Promise<void>) => () => void;
    } = $props();
    let t = $derived(translator(locale));
    let search = $state("");
    let applied = "";
    let items = $state.raw<Summary[]>([]);
    let next = $state("");
    let loading = $state(false);
    let failed = $state(false);
    let scope: AbortController | undefined;

    async function load(more = false) {
        scope?.abort();
        const request = new AbortController();
        scope = request;
        if (!more) { applied = search.trim(); items = []; next = ""; }
        loading = true;
        failed = false;
        try {
            const page = await client.list(applied, more ? next : "", request.signal);
            if (request.signal.aborted) return;
            const unique = new Map((more ? items : []).map(item => [item.id, item]));
            for (const item of page.items) unique.set(item.id, item);
            items = [...unique.values()];
            next = page.next;
        } catch { if (!request.signal.aborted) failed = true; }
        finally { if (scope === request) loading = false; }
    }

    async function open(id: string) {
        try { await client.open(id); } catch { failed = true; }
    }
    onMount(() => {
        void load();
        const release = onDataChanged(() => { void load(); });
        const refresh = onRefresh(() => load());
        return () => { scope?.abort(); release(); refresh(); };
    });
</script>

<PrimarySidebar standalone aria-label={t("title")} aria-busy={loading}>
    <div class="search">
        <Input aria-label={t("search")} placeholder={t("search")} bind:value={search} maxlength={192} />
        <Button size="sm" onclick={() => void load()}>{t("find")}</Button>
    </div>
    {#if loading}<SidebarFeedback state="loading" message={t("loading")} />
    {:else if failed}<SidebarFeedback state="error" message={t("failed")} retry={() => load()} retryLabel={t("retry")} />
    {:else if !items.length}<SidebarFeedback state="empty" message={t("empty")} />{/if}
    <SidebarMenu>
        {#each items as item (item.id)}
            <li><NavigationItem label={item.title} selected={active === item.id || active === "new:" + item.id} onclick={() => open(item.id)}>
                {#snippet icon()}<FileText aria-hidden="true" />{/snippet}
            </NavigationItem></li>
        {/each}
    </SidebarMenu>
    {#if next}<Button size="sm" variant="ghost" disabled={loading} onclick={() => void load(true)}>{t("more")}</Button>{/if}
    <CollectionNavigation client={collections} {locale} active={activeCollection} {onDataChanged} {onRefresh} />
</PrimarySidebar>

<style>
    .search { display: flex; gap: var(--milo-space-2); padding: var(--milo-space-2); min-width: 0; }
</style>
