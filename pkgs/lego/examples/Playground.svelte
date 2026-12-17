<script lang="ts">
    import type { WorkbenchState } from '../src/lib';
    import { Button } from '../src/lib/components/ui/button';
    let { bench }: { bench: WorkbenchState } = $props();
    const api = $derived(bench.molecule);
    function toggleProblem() {
        const file = bench.active;
        if (bench.problemSources.has('example')) api.problems.remove('example');
        else if (file) {
            api.problems.add('example', [
                { path: file.path, message: 'Example diagnostic', severity: 'info', line: 1 },
            ]);
            api.panel.setActive('Problems');
        }
    }
</script>

<div class="flex flex-col items-start gap-2 p-3">
    <h2>Extension examples</h2>
    <Button variant="outline" onclick={() => api.panel.setActive('editor-input')}>Editor input</Button>
    <Button
        variant="outline"
        onclick={() =>
            api.layout.setEditorGroupDirection((old) =>
                old === 'horizontal' ? 'vertical' : 'horizontal'
            )}
    >
        Rotate groups
    </Button>
    <Button
        variant="outline"
        disabled={!bench.active && !bench.problemSources.has('example')}
        onclick={toggleProblem}
    >
        {bench.problemSources.has('example') ? 'Remove diagnostic' : 'Add diagnostic'}
    </Button>
    <Button
        variant="outline"
        onclick={() => {
            api.notification.add(bench.active?.path ?? 'No open editor');
            api.panel.setActive('Notifications');
        }}
    >
        Notify
    </Button>
    <Button variant="outline" onclick={() => api.auxiliaryBar.setActive('Settings')}>
        {bench.prefs.t('menu.settings')}
    </Button>
    <p class="mt-4 text-zinc-400">Loaded extensions</p>
    {#each api.extension.getAllExtensions() as extension}
        <code>{extension.id}</code>
    {/each}
</div>
