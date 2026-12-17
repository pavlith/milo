<script lang="ts">
    import type { WorkbenchState } from '../src/lib';
    import { Button } from '../src/lib/components/ui/button';
    let { bench }: { bench: WorkbenchState } = $props();
    let pending = $derived(bench.files.filter((file) => bench.dirty(file)));
</script>

<div class="space-y-3 p-3">
    <h2>Data synchronization</h2>
    <p class="text-zinc-400">Browser storage · {pending.length} pending</p>
    {#each pending as file}
        <button class="block text-left hover:underline" onclick={() => bench.open(file)}>
            {file.path}
        </button>
    {/each}
    <Button disabled={!pending.length || bench.saving} onclick={() => bench.saveAll()}>
        {bench.prefs.t('sidebar.explore.saveAll')}
    </Button>
</div>
