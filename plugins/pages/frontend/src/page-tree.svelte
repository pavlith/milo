<script lang="ts">
    import { untrack } from "svelte";
    import {
        TreeView,
        SidebarTreeItem,
        TreeDropIndicator,
        treeDropZone,
        treeDragType,
        writeTreeDrag,
        readTreeDrag,
        createTreeDragController,
        type TreeDropZone,
    } from "@milo-platform/view/tree";
    import { paged } from "@milo-platform/view/pagination";
    import {
        SidebarFeedback,
        SidebarIconAction,
        SidebarInlineRename,
        type SidebarControl,
    } from "@milo-platform/ui/sidebar/navigation";
    import Folder from "@lucide/svelte/icons/folder";
    import FolderOpen from "@lucide/svelte/icons/folder-open";
    import FileText from "@lucide/svelte/icons/file-text";
    import PageTree from "./page-tree.svelte";
    import { translator, type Locale } from "./i18n";
    import { validTreeTitle, owner, type DocumentClient, type TreeEntry, type Ref } from "./client";
    let {
        client,
        locale,
        parent,
        active,
        selected,
        expanded,
        reveal,
        restorePaths = [],
        version,
        toggle,
        select,
        getActions,
        addChild,
        move,
        renaming,
        rename,
        cancelRename,
        scroller,
        onReady,
        onProgress,
        restoreCount = {},
        onCount,
        onDrag,
    }: {
        client: DocumentClient;
        locale: Locale;
        parent: string;
        active?: string;
        selected?: string;
        expanded: ReadonlySet<string>;
        reveal: readonly string[];
        restorePaths?: readonly (readonly string[])[];
        version: number;
        toggle: (id: string) => void;
        select: (entry: TreeEntry) => void;
        getActions: (entry: TreeEntry) => SidebarControl[];
        addChild: (entry: TreeEntry) => SidebarControl;
        move: (
            entry: Ref,
            parent: string,
            placement?: { beforeId?: string; afterId?: string; neighborRevision?: number }
        ) => void;
        renaming?: string;
        rename: (entry: TreeEntry, title: string) => Promise<void>;
        cancelRename: () => void;
        scroller?: HTMLElement | null;
        onReady?: () => void;
        onProgress: (id: string, loading: boolean) => void;
        onDrag: () => void;
        restoreCount?: Record<string, number>;
        onCount: (id: string, count: number) => void;
    } = $props();
    let t = $derived(translator(locale));
    const page = paged(
        (after, signal) => client.tree(parent, after, signal),
        "",
        (entry: TreeEntry) => entry.id
    );
    let needed = $derived(
        [reveal, ...restorePaths]
            .map((path) => (parent ? (path.includes(parent) ? path[path.indexOf(parent) + 1] : undefined) : path[0]))
            .filter(Boolean)
    );
    $effect(() => {
        parent;
        untrack(() => {
            page.invalidate(true);
            void page.refresh();
        });
        return () => page.invalidate();
    });
    $effect(() => {
        version;
        untrack(() => {
            if (page.loaded) void page.refresh();
        });
    });
    $effect(() => {
        if (
            page.loaded &&
            page.next &&
            !page.loading &&
            !page.failed &&
            (page.items.length < (restoreCount[parent] ?? 0) ||
                needed.some((id) => !page.items.some((item) => item.id === id)))
        )
            untrack(() => void page.more());
    });
    $effect(() => {
        const loading = page.loading || !page.loaded;
        const count = page.loaded ? page.items.length : undefined;
        untrack(() => {
            onProgress(parent, loading);
            if (count !== undefined) onCount(parent, count);
            if (!loading) onReady?.();
        });
    });
    $effect(() => () => onProgress(parent, false));
    const controller = createTreeDragController();
    $effect(() => () => controller.cancel());
    let target = $state<{ id: string; zone: TreeDropZone }>();
    let dragging = $state<string>();
    function over(event: DragEvent, entry: TreeEntry) {
        if (!event.dataTransfer?.types.includes(treeDragType)) return;
        event.preventDefault();
        event.stopPropagation();
        onDrag();
        const bounds = event.currentTarget instanceof HTMLElement ? event.currentTarget.getBoundingClientRect() : null;
        if (!bounds) return;
        const zone = treeDropZone(event.clientY, bounds.top, bounds.height);
        target = { id: entry.id, zone };
        event.dataTransfer.dropEffect = "move";
        controller.scroll(scroller ?? null, event.clientY);
        if (zone === "inside" && !expanded.has(entry.id)) controller.hover(entry.id, () => toggle(entry.id));
        else controller.cancel();
    }
    function drop(event: DragEvent, entry: TreeEntry) {
        const zone = target?.id === entry.id ? target.zone : "inside";
        target = undefined;
        dragging = undefined;
        controller.cancel();
        event.preventDefault();
        event.stopPropagation();
        const item = readTreeDrag(event.dataTransfer, owner);
        if (!item || item.kind === "favorite" || item.id === entry.id) return;
        move(
            item,
            zone === "inside" ? entry.id : entry.parent,
            zone === "inside"
                ? {}
                : { [zone === "before" ? "beforeId" : "afterId"]: entry.id, neighborRevision: entry.revision }
        );
    }
</script>

<TreeView
    items={page.items}
    keyOf={(item) => item.id}
    isExpanded={(item) => expanded.has(item.id)}
    canExpand={(item) => item.kind === "folder" || item.hasChildren}
>
    {#snippet header(entry, open, controls)}
        {@const Icon = entry.kind === "folder" ? (open ? FolderOpen : Folder) : FileText}
        {#snippet editableLabel()}<SidebarInlineRename
                value={entry.title}
                label={t("rename")}
                errorLabel={t("treeFailed")}
                valid={validTreeTitle}
                save={(value) => rename(entry, value)}
                cancel={cancelRename}
            />{/snippet}
        <TreeDropIndicator zone={target?.id === entry.id ? target.zone : undefined} dragging={dragging === entry.id}>
            <SidebarTreeItem
                label={entry.title}
                labelEditor={renaming === entry.id ? editableLabel : undefined}
                data-page-id={entry.id}
                selected={entry.kind === "page" ? active === entry.id : selected === entry.id}
                treeControls={controls}
                treeExpanded={open}
                expandable={entry.kind === "folder" || entry.hasChildren}
                toggleLabel={t(open ? "treeCollapse" : "treeExpand") + " · " + entry.title}
                toggle={() => toggle(entry.id)}
                actionItems={getActions(entry)}
                actionPolicy="overflow"
                overflowVisibility="hover-focus"
                contextMenu
                onclick={() => select(entry)}
                draggable={renaming !== entry.id}
                ondragstart={(event) => {
                    dragging = entry.id;
                    if (event.dataTransfer)
                        writeTreeDrag(event.dataTransfer, owner, {
                            id: entry.id,
                            revision: entry.revision,
                            kind: entry.kind,
                        });
                }}
                ondragover={(event) => over(event, entry)}
                ondrop={(event) => drop(event, entry)}
                ondragleave={() => {
                    target = undefined;
                    controller.cancel();
                }}
                ondragend={() => {
                    dragging = undefined;
                    target = undefined;
                    controller.cancel();
                }}
            >
                {#snippet actions()}<SidebarIconAction action={addChild(entry)} />{/snippet}
                {#snippet icon()}{#if entry.kind === "page" && entry.icon}<span aria-hidden="true">
                            {entry.icon}
                        </span>{:else}<Icon aria-hidden="true" />{/if}{/snippet}
            </SidebarTreeItem>
        </TreeDropIndicator>
    {/snippet}
    {#snippet branchChildren(entry)}
        <PageTree
            {client}
            {locale}
            parent={entry.id}
            {active}
            {selected}
            {expanded}
            {reveal}
            {restorePaths}
            {version}
            {toggle}
            {select}
            {getActions}
            {addChild}
            {move}
            {renaming}
            {rename}
            {cancelRename}
            {scroller}
            {onProgress}
            {restoreCount}
            {onCount}
            {onDrag}
        />
    {/snippet}
</TreeView>
{#if page.failed}<SidebarFeedback state="error" message={t("failed")} retry={page.retry} retryLabel={t("retry")} />
{:else if page.loading}<SidebarFeedback state="loading" message={t("loading")} />
{:else if page.next}<SidebarFeedback state="more" message={t("more")} more={page.more} />
{:else if page.loaded && !page.items.length && !parent}<SidebarFeedback state="empty" message={t("empty")} />{/if}
