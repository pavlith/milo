<script lang="ts">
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

<input aria-label="View draft" bind:value />
