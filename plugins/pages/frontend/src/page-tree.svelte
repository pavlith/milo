<script lang="ts">
    import { untrack } from "svelte";
    import { TreeView, SidebarTreeItem } from "@milo-platform/view/tree";
    import { paged } from "@milo-platform/view/pagination";
    import { SidebarFeedback, SidebarIconAction, type SidebarControl } from "@milo-platform/ui/sidebar/navigation";
    import Folder from "@lucide/svelte/icons/folder";
    import FolderOpen from "@lucide/svelte/icons/folder-open";
    import FileText from "@lucide/svelte/icons/file-text";
    import PageTree from "./page-tree.svelte";
    import { translator, type Locale } from "./i18n";
    import type { DocumentClient, TreeEntry } from "./client";

    let { client, locale, parent, active, selected, expanded, reveal, version, toggle, select, getActions, addChild, move, onReady }: {
        client: DocumentClient; locale: Locale; parent: string; active?: string; selected?: string;
        expanded: ReadonlySet<string>; reveal: readonly string[]; version: number;
        toggle: (id: string) => void; select: (entry: TreeEntry) => void;
        getActions: (entry: TreeEntry) => SidebarControl[];
        addChild: (entry: TreeEntry) => SidebarControl;
        onReady?: () => void;
        move: (entry: { id: string; revision: number }, parent: string) => void;
    } = $props();
    let t = $derived(translator(locale));
    const page = paged((after, signal) => client.tree(parent, after, signal), "", (entry: TreeEntry) => entry.id);
    let sought = $derived(parent ? reveal.includes(parent) ? reveal[reveal.indexOf(parent) + 1] : undefined : reveal[0]);
    $effect(() => {
        parent;
        untrack(() => { page.invalidate(true); void page.refresh(); });
        return () => page.invalidate();
    });
    $effect(() => {
        version;
        untrack(() => { if (page.loaded) void page.refresh(); });
    });
    $effect(() => {
        if (sought && page.loaded && page.next && !page.loading && !page.failed &&
            !page.items.some(item => item.id === sought)) untrack(() => void page.more());
    });
    $effect(() => { if (page.loaded || page.failed) onReady?.(); });
    const dragType = "application/x-milo-page-tree";
    let dropTarget = $state("");
    function start(event: DragEvent, entry: TreeEntry) {
        if (!event.dataTransfer) return;
        event.dataTransfer.effectAllowed = "move";
        event.dataTransfer.setData(dragType, JSON.stringify({ id: entry.id, revision: entry.revision }));
    }
    function over(event: DragEvent, target: string) {
        if (!event.dataTransfer?.types.includes(dragType)) return;
        event.preventDefault();
        event.dataTransfer.dropEffect = "move";
        dropTarget = target;
    }
    function drop(event: DragEvent, target: string) {
        dropTarget = "";
        if (!event.dataTransfer?.types.includes(dragType)) return;
        event.preventDefault();
        event.stopPropagation();
        try {
            const item = JSON.parse(event.dataTransfer.getData(dragType));
            if (typeof item.id === "string" && /^[a-f0-9]{32}$/.test(item.id) &&
                item.id !== target && Number.isSafeInteger(item.revision) && item.revision > 0) move(item, target);
        } catch { /* Ignore malformed drag data. */ }
    }
</script>

<TreeView items={page.items} keyOf={item => item.id} isExpanded={item => expanded.has(item.id)}
    canExpand={item => item.kind === "folder" || item.hasChildren}>
    {#snippet header(entry, open, controls)}
        {@const Icon = entry.kind === "folder" ? open ? FolderOpen : Folder : FileText}
        <SidebarTreeItem label={entry.title} selected={entry.kind === "page" ? active === entry.id : selected === entry.id}
            treeControls={controls} treeExpanded={open} expandable={entry.kind === "folder" || entry.hasChildren}
            toggleLabel={t(open ? "treeCollapse" : "treeExpand") + " · " + entry.title} toggle={() => toggle(entry.id)}
            actionItems={getActions(entry)} actionPolicy="overflow" overflowVisibility="hover-focus" contextMenu
            onclick={() => select(entry)} draggable="true"
            class={dropTarget === entry.id ? "page-drop-target" : undefined}
            ondragstart={event => start(event, entry)} ondragover={event => over(event, entry.id)}
            ondragleave={() => { dropTarget = ""; }} ondragend={() => { dropTarget = ""; }}
            ondrop={event => drop(event, entry.id)}>
            {#snippet actions()}<SidebarIconAction action={addChild(entry)} />{/snippet}
            {#snippet icon()}{#if entry.kind === "page" && entry.icon}<span aria-hidden="true">{entry.icon}</span>{:else}<Icon aria-hidden="true" />{/if}{/snippet}
        </SidebarTreeItem>
    {/snippet}
    {#snippet branchChildren(entry)}
        <PageTree {client} {locale} parent={entry.id} {active} {selected} {expanded} {reveal} {version} {toggle} {select} {getActions} {addChild} {move} />
    {/snippet}
</TreeView>
{#if page.failed}
    <SidebarFeedback state="error" message={t("failed")} retry={page.retry} retryLabel={t("retry")} />
{:else if page.loading}
    <SidebarFeedback state="loading" message={t("loading")} />
{:else if page.next}
    <SidebarFeedback state="more" message={t("more")} more={page.more} />
{:else if page.loaded && !page.items.length && !parent}
    <SidebarFeedback state="empty" message={t("empty")} />
{/if}

<style>
    :global(.page-drop-target) { outline: var(--milo-focus-width) solid var(--ring); outline-offset: -2px; }
</style>
