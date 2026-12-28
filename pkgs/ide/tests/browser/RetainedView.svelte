<script lang="ts">
    import { usePaneVisibility } from '../../src/shared/components/context';
    const paneVisible = usePaneVisibility();
    let {
        visible,
        toolbar,
        bench,
    }: {
        visible?: boolean;
        toolbar?: HTMLDivElement;
        bench?: import('../../src/lib/workbench/state.svelte').WorkbenchState;
    } = $props();
    let value = $state('');
</script>

<input data-visible={paneVisible?.()} data-toolbar={!!toolbar} aria-label="View draft" bind:value />
