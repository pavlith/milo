<script lang="ts">
    import type { WorkbenchState } from '../workbench/state.svelte';
    import type { Document } from '../workspace/documents';
    import { CommandPicker } from '@milo-platform/ui/command';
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

<CommandPicker
    closeLabel={bench.prefs.t('editor.close')}
    bind:open={bench.quickOpen}
    bind:query={filter}
    title={bench.prefs.t('picker.files.title')}
    inputLabel={bench.prefs.t('picker.files.input')}
    listLabel={bench.prefs.t('picker.files.list')}
    items={matches}
    keyOf={(item) => item.path}
    select={open}
    empty={bench.prefs.t('picker.files.empty')}
>
    {#snippet row(file)}<span class="truncate">{file.path}</span>{/snippet}
</CommandPicker>
