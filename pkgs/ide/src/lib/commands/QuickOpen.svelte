<script lang="ts">
    import CommandCenter from '../../desktop/components/command.svelte';
    import type { WorkbenchState } from '../workbench/state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    let query = $state('');
</script>

<CommandCenter bind:open={bench.quickOpen} bind:query runtime={bench.runtime} providerScope="files" />
