<script lang="ts">
    import type { Snippet } from 'svelte';
    import type { PanelTab } from '../../runtime/contributions.ts';
    import { useSurface } from '../../shared/components/surface.svelte';

    let { entry, visible, children }: {
        entry: PanelTab;
        visible: boolean;
        children: Snippet<[HTMLDivElement | undefined]>;
    } = $props();
    let toolbar = $state.raw<HTMLDivElement>();
    const mounted = useSurface(() => entry, () => visible);
</script>

{#if mounted()}
    <div class="flex h-full min-h-0 flex-col">
        {#if entry.toolbar}
            <div bind:this={toolbar} class="milo-panel-toolbar-surface shrink-0 empty:hidden"></div>
        {/if}
        <div class="min-h-0 flex-1 overflow-hidden">
            {@render children(toolbar)}
        </div>
    </div>
{/if}
