<script lang="ts">
    import { untrack } from "svelte";
    import FolderTree from "./folder-tree.svelte";
    import { Button } from "@milo-platform/ui/button";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { NavigationItem, type SidebarControl } from "@milo-platform/ui/sidebar/navigation";
    import { paged } from "@milo-platform/view/pagination";
    import { TreeView } from "@milo-platform/view/tree";
    import Folder from "@lucide/svelte/icons/folder";
    import Chevron from "@lucide/svelte/icons/chevron-right";
    import type { Entry } from "./client";
    import type { DesktopClient } from "./desktop-client";
    import type { Translate } from "./i18n";

    let { client, parent, active, expanded, reveal, refresh, t, toggle, select, actions: entryControls, drop }: {
        client: DesktopClient; parent: string; active?: string; expanded: ReadonlySet<string>;
        reveal: readonly string[]; refresh: number; t: Translate;
        toggle: (id: string) => void; select: (id: string) => void;
        actions?: (entry: Entry) => SidebarControl[];
        drop?: (source: string, parent: string) => void;
    } = $props();

    const page = paged((after, signal) => client.list({ resource: parent, after, folders: true }, signal), "", (entry: Entry) => entry.id);
    let sought = $derived(reveal[reveal.indexOf(parent) + 1]);
    $effect(() => {
        parent; refresh;
        untrack(() => { page.invalidate(true); void page.refresh(); });
        return () => page.invalidate();
    });
    $effect(() => {
        if (sought && page.loaded && page.next && !page.loading && !page.failed &&
            !page.items.some(({id}) => id === sought)) untrack(() => void page.more());
    });
</script>

<TreeView items={page.items} keyOf={(entry) => entry.id} isExpanded={(entry) => expanded.has(entry.id)}>
    {#snippet header(entry, open, controls)}
        <NavigationItem label={entry.name} selected={entry.id === active} data-tree-node={controls}
            actionItems={entryControls?.(entry)} actionPolicy="overflow" contextMenu onclick={() => select(entry.id)}
            draggable={drop ? "true" : undefined}
            ondragstart={drop ? (event) => {
                if (!event.dataTransfer) return;
                event.dataTransfer.effectAllowed = "move";
                event.dataTransfer.setData("application/x-milo-drive", entry.id);
            } : undefined}
            ondragover={drop ? (event) => {
                if (event.dataTransfer?.types.includes("application/x-milo-drive")) event.preventDefault();
            } : undefined}
            ondrop={drop ? (event) => {
                const id = event.dataTransfer?.getData("application/x-milo-drive");
                if (id && id !== entry.id) { event.preventDefault(); drop?.(id, entry.id); }
            } : undefined}>
            {#snippet icon()}<Folder aria-hidden="true" />{/snippet}
            {#snippet actions()}
                <Button variant="ghost" size="icon-xs" data-tree-toggle aria-expanded={open} aria-controls={controls}
                    aria-label={t(open ? "collapseFolder" : "expandFolder") + " · " + entry.name} onclick={() => toggle(entry.id)}>
                    <Chevron class={open ? "rotate-90" : undefined} aria-hidden="true" />
                </Button>
            {/snippet}
        </NavigationItem>
    {/snippet}
    {#snippet branchChildren(entry)}
        <FolderTree {client} parent={entry.id} {active} {expanded} {refresh} {reveal} {t} {toggle} {select} actions={entryControls} {drop} />
    {/snippet}
</TreeView>
{#if page.loading}<LoadingState message={t("loading")} />{/if}
{#if page.failed}
    <Button size="xs" variant="outline" onclick={page.retry}>{t("retry")}</Button>
{:else if page.next}
    <Button size="xs" variant="ghost" disabled={page.loading} onclick={page.more}>{t("more")}</Button>
{/if}
