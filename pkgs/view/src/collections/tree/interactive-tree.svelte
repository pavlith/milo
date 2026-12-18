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
    import { onDestroy, type Snippet } from "svelte";
    import { SvelteSet } from "svelte/reactivity";
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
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
        onLoadData?: (item: T) => Promise<void>;
        onLoadError?: (error: unknown, item: T) => void;
        onDropTree?: (source: T, target: T) => void;
        renderTitle?: Snippet<[T, number, boolean]>;
        onRename?: (item: T) => void;
        onDropRoot?: (source: T) => void;
        wrapRow?: Snippet<[T, Snippet]>;
    } = $props();
    const loading = new SvelteSet<TreeKey>();
    // Only this mounted tree can provide a drag source; external payloads are never trusted.
    let dragged: T | undefined;
    let failure = $state("");
    let disposed = false;
    onDestroy(() => {
        disposed = true;
        dragged = undefined;
    });
    const leaf = (item: T) => item.isLeaf ?? !item.children?.length;
    async function toggle(item: T) {
        if (item.disabled || leaf(item)) return;
        const opening = !expandKeys.includes(item.id);
        expandKeys = opening ? [...expandKeys, item.id] : expandKeys.filter((key) => key !== item.id);
        onExpand?.(expandKeys, item);
        if (!opening || !onLoadData || loadedKeys.includes(item.id) || loading.has(item.id)) return;
        loading.add(item.id);
        failure = "";
        try {
            await onLoadData(item);
            if (disposed) return;
            loadedKeys = [...loadedKeys.filter((key) => key !== item.id), item.id];
        } catch (error) {
            if (disposed) return;
            failure = String(error);
            onLoadError?.(error, item);
        } finally {
            loading.delete(item.id);
        }
    }
    function contains(node: TreeNode, id: TreeKey): boolean {
        return node.id === id || !!node.children?.some((child) => contains(child, id));
    }
    function canDrop(target: T): boolean {
        return !!dragged && !dragged.disabled && !target.disabled && !contains(dragged, target.id);
    }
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
                <div class="tree-row" class:active={activeKey === item.id}>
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
                    <button
                        type="button"
                        data-tree-node={leaf(item) ? "" : controls}
                        aria-controls={leaf(item) ? undefined : controls}
                        aria-expanded={leaf(item) ? undefined : open}
                        aria-current={activeKey === item.id ? "true" : undefined}
                        aria-busy={loading.has(item.id)}
                        disabled={item.disabled}
                        {draggable}
                        onkeydown={(event) => {
                            if (event.key === "F2" && onRename) {
                                event.preventDefault();
                                onRename(item);
                            }
                        }}
                        onclick={() => {
                            activeKey = item.id;
                            onSelect?.(item);
                        }}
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
                            if (canDrop(item)) event.preventDefault();
                        }}
                        ondrop={(event) => {
                            if (dragged) event.stopPropagation();
                            if (canDrop(item) && dragged) {
                                event.preventDefault();
                                onDropTree?.(dragged, item);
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
                </div>
            {/snippet}
            {#if wrapRow}{@render wrapRow(item, row)}{:else}{@render row()}{/if}
        {/snippet}
        {#snippet branchChildren(item)}{@render branch((item.children ?? []) as T[])}{/snippet}
    </TreeView>
{/snippet}
<div
    class={classes}
    role="group"
    aria-label={label}
    use:treeKeyboard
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
    {@render branch(data)}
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
