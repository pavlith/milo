<script module lang="ts">
    import type { Snippet, Component } from 'svelte';
    import type { UniqueId } from '../../typings';
    import type { WorkbenchState } from '../../workbench/state.svelte';
    export interface ITreeNodeItemProps<T = unknown> {
        id: UniqueId;
        name?: string;
        disabled?: boolean;
        isLeaf?: boolean;
        isEditable?: boolean;
        icon?: string | Component<{ class?: string }>;
        children?: ITreeNodeItemProps<T>[];
        data?: T;
    }
    type NodeItem = ITreeNodeItemProps;
    export interface ITreeProps {
        bench?: WorkbenchState;
        data?: NodeItem[];
        class?: string;
        draggable?: boolean;
        expandKeys?: UniqueId[];
        loadedKeys?: UniqueId[];
        activeKey?: UniqueId;
        onExpand?: (keys: UniqueId[], item: NodeItem) => void;
        onSelect?: (item: NodeItem) => void;
        onTreeClick?: () => void;
        onRightClick?: (event: MouseEvent, item: NodeItem) => void;
        onLoadData?: (item: NodeItem) => Promise<void>;
        onLoadError?: (error: unknown, item: NodeItem) => void;
        onDropTree?: (source: NodeItem, target: NodeItem) => void;
        renderTitle?: Snippet<[NodeItem, number, boolean]>;
    }
</script>

<script lang="ts">
    import { SvelteSet } from 'svelte/reactivity';
    import { ChevronRight } from '@lucide/svelte';
    import Icon from '../../icons/Icon.svelte';
    import FolderTree from '../../explorer/FileTree.svelte';
    let {
        bench,
        data = [],
        class: classes,
        draggable = false,
        expandKeys = $bindable([]),
        loadedKeys = $bindable([]),
        activeKey = $bindable(),
        onExpand,
        onSelect,
        onTreeClick,
        onRightClick,
        onLoadData,
        onLoadError,
        onDropTree,
        renderTitle,
    }: ITreeProps = $props();
    const loading = new SvelteSet<UniqueId>();
    let dragged: NodeItem | undefined;
    let failure = $state('');
    async function select(item: NodeItem, leaf: boolean) {
        if (item.disabled) return;
        activeKey = item.id;
        onSelect?.(item);
        onTreeClick?.();
        if (leaf) return;
        const opening = !expandKeys.includes(item.id);
        expandKeys = opening ? [...expandKeys, item.id] : expandKeys.filter((key) => key !== item.id);
        onExpand?.(expandKeys, item);
        if (!opening || !onLoadData || loadedKeys.includes(item.id) || loading.has(item.id)) return;
        loading.add(item.id);
        failure = '';
        try {
            await onLoadData(item);
            loadedKeys = [...loadedKeys, item.id];
        } catch (error) {
            failure = String(error);
            onLoadError?.(error, item);
        } finally {
            loading.delete(item.id);
        }
    }
    function canDrop(item: NodeItem, source: NodeItem | undefined): source is NodeItem {
        return (
            !!source &&
            !item.disabled &&
            item.id !== source.id &&
            !source.children?.some((child) => contains(child, item.id))
        );
    }
    function contains(node: NodeItem, id: UniqueId): boolean {
        return node.id === id || !!node.children?.some((child) => contains(child, id));
    }
</script>

{#snippet branch(nodes: NodeItem[])}
    <ul>
        {#each nodes as item, index (item.id)}
            {@const leaf = item.isLeaf ?? !item.children?.length}
            {@const expanded = expandKeys.includes(item.id)}
            <li>
                <button
                    type="button"
                    class="flex w-full items-center gap-1 px-1 text-left hover:bg-muted"
                    class:bg-accent={activeKey === item.id}
                    aria-expanded={leaf ? undefined : expanded}
                    aria-busy={loading.has(item.id)}
                    disabled={item.disabled}
                    {draggable}
                    onclick={() => select(item, leaf)}
                    oncontextmenu={(event) => {
                        if (onRightClick) {
                            event.preventDefault();
                            onRightClick(event, item);
                        }
                    }}
                    ondragstart={(event) => {
                        dragged = item;
                        event.dataTransfer?.setData('text/plain', String(item.id));
                    }}
                    ondragend={() => (dragged = undefined)}
                    ondragover={(event) => {
                        if (canDrop(item, dragged)) event.preventDefault();
                    }}
                    ondrop={(event) => {
                        if (canDrop(item, dragged)) {
                            event.preventDefault();
                            onDropTree?.(dragged, item);
                            dragged = undefined;
                        }
                    }}
                >
                    {#if !leaf}<ChevronRight size={14} class={expanded ? 'rotate-90' : ''} />{:else}<span
                            class="w-3.5"
                        ></span>{/if}
                    {#if typeof item.icon === 'string'}<Icon
                            icon={item.icon}
                        />{:else if item.icon}<item.icon class="size-4" />{/if}
                    {#if renderTitle}{@render renderTitle(item, index, leaf)}{:else}{item.name ??
                            item.id}{/if}
                </button>
                {#if expanded && !leaf && item.children}<div class="pl-4">
                        {@render branch(item.children)}
                    </div>{/if}
            </li>
        {/each}
    </ul>
{/snippet}
{#if bench}<FolderTree {bench} />{:else}<div class={classes}>
        {@render branch(data)}{#if failure}<p role="alert">{failure}</p>{/if}
    </div>{/if}
