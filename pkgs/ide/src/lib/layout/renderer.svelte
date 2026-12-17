<script lang="ts">
    import type { Snippet } from 'svelte';
    import type { PaneGroup } from 'paneforge';
    import { ResizablePaneGroup, ResizablePane, ResizableHandle } from '@milo-platform/ui/resizable';
    import type { LayoutNode } from './model';
    import { paneOptions } from './projection';
    import Renderer from './renderer.svelte';

    let { node, renderRegion, registerGroup }: {
        node: LayoutNode;
        renderRegion: Snippet<[string]>;
        registerGroup: (id: string, group: PaneGroup, element: HTMLElement) => () => void;
    } = $props();

    let paneGroup = $state.raw<PaneGroup>();
    let element = $state.raw<HTMLElement | null>(null);
    const splitId = $derived(node.kind === 'split' ? node.id : undefined);

    $effect(() => {
        const id = splitId;
        const group = paneGroup;
        const ref = element;
        if (id !== undefined && group && ref) return registerGroup(id, group, ref);
    });
</script>

{#if node.kind === 'split'}
    <ResizablePaneGroup direction={node.direction} bind:paneGroup bind:ref={element}>
        {#each node.children as child, index (child.id)}
            {#if index > 0}<ResizableHandle class="z-10 hover:bg-ring" />{/if}
            <ResizablePane order={index + 1} {...paneOptions(child, node.children.length === 1)}>
                <Renderer node={child} {renderRegion} {registerGroup} />
            </ResizablePane>
        {/each}
    </ResizablePaneGroup>
{:else}
    {@render renderRegion(node.id)}
{/if}
