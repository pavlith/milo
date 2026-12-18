<script module lang="ts">
    import type { Snippet, Component } from 'svelte';
    import type { UniqueId } from '../../typings';
    import type { WorkbenchState } from '../../workbench/state.svelte';
    export interface TreeNodeItem<T = unknown> {
        id: UniqueId;
        name?: string;
        disabled?: boolean;
        isLeaf?: boolean;
        isEditable?: boolean;
        icon?: string | Component<{ class?: string }>;
        children?: TreeNodeItem<T>[];
        data?: T;
    }
    type NodeItem = TreeNodeItem;
    export interface TreeProps {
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
    import { InteractiveTree } from '@milo-platform/view/tree';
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
    }: TreeProps = $props();
</script>

{#if bench}<FolderTree {bench} />{:else}
    <InteractiveTree
        {data}
        class={classes}
        {draggable}
        bind:expandKeys
        bind:loadedKeys
        bind:activeKey
        {onExpand}
        onSelect={(item) => {
            onSelect?.(item);
            onTreeClick?.();
        }}
        {onRightClick}
        {onLoadData}
        {onLoadError}
        {onDropTree}
    >
        {#snippet renderTitle(item, index, leaf)}
            {#if typeof item.icon === 'string'}<Icon icon={item.icon} />{:else if item.icon}<item.icon
                    class="size-4"
                />{/if}
            {#if renderTitle}{@render renderTitle(item, index, leaf)}{:else}{item.name ?? item.id}{/if}
        {/snippet}
    </InteractiveTree>
{/if}
