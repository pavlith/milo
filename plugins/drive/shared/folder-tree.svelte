<script lang="ts">
    import { untrack } from "svelte";
    import FolderTree from "./folder-tree.svelte";
    import { Button } from "@milo-platform/ui/button";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { NavigationItem, type SidebarControl } from "@milo-platform/ui/sidebar/navigation";
    import { paged } from "@milo-platform/view/pagination";
    import { TreeView, TreeToggle } from "@milo-platform/view/tree";
    import FolderOpen from "@lucide/svelte/icons/folder-open";
    import { fileIcon } from "./file-icon";
    import type { Entry } from "./client";
    import type { DesktopClient } from "./desktop-client";
    import { startDriveDrag, acceptDriveDrag, readDriveDrag } from "./drag";
    import type { Translate } from "./i18n";

    let { client, parent, active, expanded, reveal, refresh, t, toggle, select, actions: entryControls, drop, files = false }: {
        client: DesktopClient; parent: string; active?: string; expanded: ReadonlySet<string>;
        reveal: readonly string[]; refresh: number; t: Translate;
        toggle: (id: string) => void; select: (id: string) => void;
        actions?: (entry: Entry) => SidebarControl[];
        drop?: (sources: string[], parent: string, copy?: boolean) => void;
        files?: boolean;
    } = $props();

    let dropTarget = $state("");
    const page = paged((after, signal) => client.list({ resource: parent, after, folders: !files, sort: "name" }, signal), "", (entry: Entry) => entry.id);
    let sought = $derived(reveal.includes(parent) ? reveal[reveal.indexOf(parent) + 1] : undefined);
    $effect(() => {
        parent; files;
        untrack(() => { page.invalidate(true); void page.refresh(); });
        return () => page.invalidate();
    });
    $effect(() => {
        refresh;
        untrack(() => { if (page.loaded) void page.refresh(); });
    });
    $effect(() => {
        if (sought && page.loaded && page.next && !page.loading && !page.failed &&
            !page.items.some(({id}) => id === sought)) untrack(() => void page.more());
    });
</script>

<TreeView items={page.items} keyOf={(entry) => entry.id} isExpanded={(entry) => expanded.has(entry.id)} canExpand={(entry) => entry.kind === "folder"}>
    {#snippet header(entry, open, controls)}
        {@const Icon = entry.kind === "folder" && open ? FolderOpen : fileIcon(entry)}
        <NavigationItem label={entry.name} selected={entry.id === active} data-tree-node={controls} data-drive-entry={entry.id}
            actionItems={entryControls?.(entry)} actionPolicy="overflow" overflowVisibility="hover-focus" contextMenu onclick={() => select(entry.id)}
            class={dropTarget === entry.id ? "drive-drop-target" : undefined}
            draggable={drop ? "true" : undefined}
            ondragstart={drop ? (event) => startDriveDrag(event, [entry.id]) : undefined}
            ondragover={drop && entry.kind === "folder" ? (event) => { if (acceptDriveDrag(event)) dropTarget = entry.id; } : undefined}
            ondragleave={() => { dropTarget = ""; }}
            ondragend={() => { dropTarget = ""; }}
            ondrop={drop && entry.kind === "folder" ? (event) => {
                dropTarget = "";
                if (!acceptDriveDrag(event)) return;
                event.stopPropagation();
                const ids = readDriveDrag(event.dataTransfer);
                if (ids.length) drop?.(ids, entry.id, event.ctrlKey);
            } : undefined}>
            {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
            {#snippet leadingControl()}
                {#if entry.kind === "folder"}
                    <TreeToggle expanded={open} {controls} label={t(open ? "collapseFolder" : "expandFolder") + " · " + entry.name}
                        toggle={() => toggle(entry.id)} />
                {:else}
                    <span class="leaf-spacer" aria-hidden="true"></span>
                {/if}
            {/snippet}
        </NavigationItem>
    {/snippet}
    {#snippet branchChildren(entry)}
        <FolderTree {client} parent={entry.id} {active} {expanded} {refresh} {reveal} {t} {toggle} {select} actions={entryControls} {drop} {files} />
    {/snippet}
</TreeView>
{#if page.loading}<LoadingState message={t("loading")} />{/if}
{#if page.failed}
    <Button size="xs" variant="outline" onclick={page.retry}>{t("retry")}</Button>
{:else if page.next}
    <Button size="xs" variant="ghost" disabled={page.loading} onclick={page.more}>{t("more")}</Button>
{/if}

<style>
    .leaf-spacer { display: block; inline-size: calc(var(--milo-control) - var(--milo-space-2)); }
    :global(.drive-drop-target) { outline: var(--milo-focus-width) solid var(--ring); outline-offset: -2px; }
</style>
