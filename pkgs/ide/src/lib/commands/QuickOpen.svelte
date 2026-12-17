<script lang="ts">
    import type { WorkbenchState } from '../workbench/state.svelte';
    import type { Document } from '../workspace/documents';
    import PickerDialog from '../components/overlay/PickerDialog.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    let filter = $state('');

    let matches = $derived(
        bench.files.filter((file) => file.path.toLowerCase().includes(filter.trim().toLowerCase()))
    );
    function open(file: Document) {
        bench.quickOpen = false;
        bench.open(file);
    }
</script>

<PickerDialog
    bind:open={bench.quickOpen}
    bind:query={filter}
    title="Search files by name"
    inputLabel="File name"
    listLabel="Files"
    items={matches}
    select={open}
    empty="No matching files"
>
    {#snippet row(file)}<span class="truncate">{file.path}</span>{/snippet}
</PickerDialog>
