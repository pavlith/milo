<script module lang="ts">
    export type TreeKey = string | number;
    export interface TreeNode<T = unknown> {
        id: TreeKey;
        name?: string;
        disabled?: boolean;
        isLeaf?: boolean;
        children?: TreeNode<T>[];
        data?: T;
    }
</script>

<script lang="ts" generics="T extends TreeNode">
    import { onDestroy, tick, type Snippet } from "svelte";
    import { SvelteSet } from "svelte/reactivity";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { selectTreeRange, treeAncestors } from './navigation';
    import { treeDropZone, type TreeDropZone } from './drag-controller';
    import TreeView from "./tree-view.svelte";
    import { treeKeyboard } from "./keyboard";

    let {
        data = [],
        label,
        class: classes,
        draggable = false,
        expandKeys = $bindable([]),
        loadedKeys = $bindable([]),
        activeKey = $bindable(),
        onExpand,
        onSelect,
        onRightClick,
        onLoadData,
        onLoadError,
        onDropTree,
        renderTitle,
        wrapRow,
        onRename,
        onDropRoot,
        multiSelect = false,
        selectedKeys = $bindable([]),
        onSelectionChange,
        revealKey,
        onDropPlacement,
        canDrop: allowDrop,
        commitRename,
        renameLabel,
        pageSize,
        loadMoreLabel,

    }: {
        data?: T[];
        label?: string;
        class?: string;
        draggable?: boolean;
        expandKeys?: TreeKey[];
        loadedKeys?: TreeKey[];
        activeKey?: TreeKey;
        onExpand?: (keys: TreeKey[], item: T) => void;
        onSelect?: (item: T) => void;
        onRightClick?: (event: MouseEvent, item: T) => void;
        onLoadData?: (item: T, signal: AbortSignal) => Promise<void>;
        onLoadError?: (error: unknown, item: T) => void;
        onDropTree?: (source: T, target: T) => void;
        renderTitle?: Snippet<[T, number, boolean]>;
        onRename?: (item: T) => void;
        onDropRoot?: (source: T) => void;
        multiSelect?: boolean;
        selectedKeys?: TreeKey[];
        onSelectionChange?: (keys: TreeKey[]) => void;
        revealKey?: TreeKey;
        onDropPlacement?: (source: T, target: T, zone: TreeDropZone) => void;
        canDrop?: (source: T, target: T, zone: TreeDropZone) => boolean;
        commitRename?: (item: T, name: string) => Promise<void> | void;
        renameLabel?: string;
        pageSize?: number;
        loadMoreLabel?: string;
        wrapRow?: Snippet<[T, Snippet]>;
    } = $props();
    let root: HTMLDivElement;
    let anchor: TreeKey | undefined;
    let renaming = $state<T>();
    let name = $state('');
    let renameBusy = $state(false);
    let visiblePages = $state(1);
    const loads = new Map<TreeKey, AbortController>();
    const loading = new SvelteSet<TreeKey>();
    // Only this mounted tree can provide a drag source; external payloads are never trusted.
    let dragged: T | undefined;
    let failure = $state("");
    let disposed = false;
    onDestroy(() => {
        disposed = true;
        for (const controller of loads.values()) controller.abort();
        loads.clear();
        dragged = undefined;
    });
    const leaf = (item: T) => item.isLeaf ?? !item.children?.length;
    async function toggle(item: T) {
        if (item.disabled || leaf(item)) return;
        const opening = !expandKeys.includes(item.id);
        expandKeys = opening ? [...expandKeys, item.id] : expandKeys.filter((key) => key !== item.id);
        onExpand?.(expandKeys, item);
        if (!opening || !onLoadData || loadedKeys.includes(item.id) || loading.has(item.id)) return;
        const controller = new AbortController();
        loads.set(item.id, controller);
        loading.add(item.id);
        failure = "";
        try {
            await onLoadData(item, controller.signal);
            if (disposed || controller.signal.aborted) return;
            loadedKeys = [...loadedKeys.filter((key) => key !== item.id), item.id];
        } catch (error) {
            if (disposed || controller.signal.aborted) return;
            failure = String(error);
            onLoadError?.(error, item);
        } finally {
            if (loads.get(item.id) === controller) { loads.delete(item.id); loading.delete(item.id); }
        }
    }
    function contains(node: TreeNode, id: TreeKey): boolean {
        return node.id === id || !!node.children?.some((child) => contains(child, id));
    }
    function canDrop(target: T, zone: TreeDropZone): boolean {
        return !!dragged && !dragged.disabled && !target.disabled && !contains(dragged, target.id) && (allowDrop?.(dragged, target, zone) ?? true);
    }
    function visibleOrder(nodes: T[]): TreeKey[] {
        return nodes.flatMap(item => item.disabled ? [] : [item.id,
            ...(expandKeys.includes(item.id) ? visibleOrder((item.children ?? []) as T[]) : [])]);
    }
    function select(item: T, event: MouseEvent) {
        activeKey = item.id;
        if (multiSelect) {
            selectedKeys = selectTreeRange(visibleOrder(data), selectedKeys, anchor, item.id,
                { range: event.shiftKey, toggle: event.ctrlKey || event.metaKey, additive: event.ctrlKey || event.metaKey });
            if (!event.shiftKey) anchor = item.id;
            onSelectionChange?.(selectedKeys);
        }
        onSelect?.(item);
    }
    function focusRename(input: HTMLInputElement) { input.focus(); input.select(); }
    function focusRow(key: TreeKey) {
        void tick().then(() => {
            if (!disposed) Array.from(root.querySelectorAll<HTMLButtonElement>('[data-tree-key]'))
                .find(row => row.dataset.treeKey === String(key))?.focus();
        });
    }
    function selectionEvents(node: HTMLElement) {
        node.addEventListener('keydown', selectionKeyboard);
        return { destroy: () => node.removeEventListener('keydown', selectionKeyboard) };
    }
    function selectionKeyboard(event: KeyboardEvent) {
        if (!multiSelect || !(event.target instanceof HTMLButtonElement) || !event.target.matches('[data-tree-key]')) return;
        const order = visibleOrder(data);
        if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'a') {
            event.preventDefault(); selectedKeys = order; onSelectionChange?.(selectedKeys); return;
        }
        if (!event.shiftKey || !['ArrowUp', 'ArrowDown'].includes(event.key)) return;
        const current = order.find(key => String(key) === (event.target as HTMLButtonElement).dataset.treeKey);
        const target = order[order.indexOf(current!) + (event.key === 'ArrowDown' ? 1 : -1)];
        if (target === undefined) return;
        event.preventDefault(); anchor ??= current;
        selectedKeys = selectTreeRange(order, selectedKeys, anchor, target, { range: true });
        activeKey = target; onSelectionChange?.(selectedKeys); focusRow(target);
    }
    function startRename(item: T) {
        if (commitRename) { renaming = item; name = item.name ?? String(item.id); }
        else onRename?.(item);
    }
    async function finishRename() {
        if (!renaming || renameBusy || !name.trim()) return;
        const item = renaming;
        renameBusy = true; failure = '';
        try { await commitRename?.(item, name.trim()); if (!disposed) { renaming = undefined; focusRow(item.id); } }
        catch (error) { if (!disposed) failure = String(error); }
        finally { renameBusy = false; }
    }
    $effect(() => {
        const key = revealKey;
        if (key === undefined) return;
        const path = treeAncestors(data, key, item => item.id, item => item.children as T[] | undefined);
        if (!path) return;
        const next = new Set(expandKeys);
        for (const item of path) next.add(item.id);
        if (next.size !== expandKeys.length) expandKeys = [...next];
        void tick().then(() => {
            if (disposed || !root) return;
            const row = Array.from(root.querySelectorAll<HTMLElement>('[data-tree-key]'))
                .find(row => row.dataset.treeKey === String(key));
            row?.scrollIntoView({ block: 'nearest' });
        });
    });
</script>

{#snippet branch(nodes: T[])}
    <TreeView
        items={nodes}
        keyOf={(item) => item.id}
        isExpanded={(item) => expandKeys.includes(item.id)}
        canExpand={(item) => !leaf(item)}
    >
        {#snippet header(item, open, controls)}
            {#snippet row()}
                <div class="tree-row" class:active={multiSelect ? selectedKeys.includes(item.id) : activeKey === item.id}>
                    {#if leaf(item)}<span class="leaf-spacer" aria-hidden="true"></span>{:else}
                    <button
                        type="button"
                        data-tree-toggle
                        aria-label={item.name ?? String(item.id)}
                        aria-expanded={leaf(item) ? undefined : open}
                        disabled={item.disabled || leaf(item)}
                        tabindex="-1"
                        onclick={() => toggle(item)}
                    >
                        {#if !leaf(item)}<ChevronRight class={open ? "rotate-90" : ""} size={14} />{/if}
                    </button>
                    {/if}
                    <button
                        type="button"
                        data-tree-key={String(item.id)}
                        aria-pressed={multiSelect ? selectedKeys.includes(item.id) : undefined}
                        data-tree-node={leaf(item) ? "" : controls}
                        aria-controls={leaf(item) ? undefined : controls}
                        aria-expanded={leaf(item) ? undefined : open}
                        aria-current={activeKey === item.id ? "true" : undefined}
                        aria-busy={loading.has(item.id)}
                        disabled={item.disabled}
                        {draggable}
                        onkeydown={(event) => {
                            if (event.key === "F2" && (onRename || commitRename)) {
                                event.preventDefault();
                                startRename(item);
                            }
                        }}
                        onclick={(event) => select(item, event)}
                        oncontextmenu={(event) => {
                            if (onRightClick) {
                                event.preventDefault();
                                onRightClick(event, item);
                            }
                        }}
                        ondragstart={(event) => {
                            dragged = item;
                            event.dataTransfer?.setData("text/plain", String(item.id));
                        }}
                        ondragend={() => (dragged = undefined)}
                        ondragover={(event) => {
                            if (dragged) event.stopPropagation();
                            const bounds = event.currentTarget.getBoundingClientRect();
                            const zone = onDropPlacement ? treeDropZone(event.clientY, bounds.top, bounds.height) : 'inside';
                            if (canDrop(item, zone)) event.preventDefault();
                        }}
                        ondrop={(event) => {
                            if (dragged) event.stopPropagation();
                            const bounds = event.currentTarget.getBoundingClientRect();
                            const zone = onDropPlacement ? treeDropZone(event.clientY, bounds.top, bounds.height) : 'inside';
                            if (canDrop(item, zone) && dragged) {
                                event.preventDefault();
                                if (onDropPlacement) onDropPlacement(dragged, item, zone);
                                else onDropTree?.(dragged, item);
                                dragged = undefined;
                            }
                        }}
                    >
                        {#if renderTitle}{@render renderTitle(
                                item,
                                nodes.indexOf(item),
                                leaf(item),
                            )}{:else}{item.name ?? item.id}{/if}
                    </button>
                    {#if renaming?.id === item.id}
                        <input use:focusRename aria-label={renameLabel ?? item.name ?? String(item.id)} bind:value={name} disabled={renameBusy}
                            onkeydown={event => {
                                if (event.key === 'Enter') { event.preventDefault(); void finishRename(); }
                                if (event.key === 'Escape' && !renameBusy) { event.preventDefault(); renaming = undefined; focusRow(item.id); }
                            }} />
                    {/if}
                </div>
            {/snippet}
            {#if wrapRow}{@render wrapRow(item, row)}{:else}{@render row()}{/if}
        {/snippet}
        {#snippet branchChildren(item)}{@render branch((item.children ?? []) as T[])}{/snippet}
    </TreeView>
{/snippet}
<div
    bind:this={root}
    class={classes}
    role="group"
    aria-label={label}
    use:treeKeyboard
    use:selectionEvents
    ondragover={(event) => {
        if (dragged && onDropRoot) event.preventDefault();
    }}
    ondrop={(event) => {
        if (dragged && onDropRoot) {
            event.preventDefault();
            onDropRoot(dragged);
            dragged = undefined;
        }
    }}
>
    {@render branch(pageSize && loadMoreLabel ? data.slice(0, pageSize * visiblePages) : data)}
    {#if pageSize && loadMoreLabel && data.length > pageSize * visiblePages}
        <button type="button" onclick={() => visiblePages++}>{loadMoreLabel}</button>
    {/if}
    {#if failure}<p role="alert">{failure}</p>{/if}
</div>

<style>
    .tree-row {
        display: flex;
        align-items: center;
        min-width: 0;
    }
    .tree-row:hover {
        background: var(--muted);
    }
    .active {
        background: var(--accent);
        color: var(--accent-foreground);
    }
    button {
        display: flex;
        align-items: center;
        gap: 0.25rem;
        text-align: start;
        min-height: var(--milo-sidebar-row-height, 28px);
    }
    .leaf-spacer { width: 18px; flex-shrink: 0; }
    button[data-tree-toggle] {
        width: 18px;
        flex-shrink: 0;
        justify-content: center;
    }
    button[data-tree-node] {
        flex: 1;
        min-width: 0;
    }
    button:focus-visible {
        outline: 2px solid var(--ring);
        outline-offset: -2px;
    }
    button:disabled {
        opacity: 0.5;
    }
</style>
