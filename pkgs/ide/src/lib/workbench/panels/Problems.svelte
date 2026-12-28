<script lang="ts">
    import type { WorkbenchState } from '../state.svelte';
    import { CircleX, TriangleAlert, Info } from '@lucide/svelte';
    import { Input } from '@milo-platform/ui/input';
    let { bench, visible }: { bench: WorkbenchState; visible: boolean } = $props();
    let filter = $state('');
    const icons = { error: CircleX, warning: TriangleAlert, info: Info };
    const groups = $derived.by(() => {
        const result = new Map<string, typeof bench.problems>();
        if (!visible) return result;
        const text = filter.toLowerCase();
        for (const issue of bench.problems) {
            if (![issue.message, issue.path, issue.severity].some((s) => s.toLowerCase().includes(text)))
                continue;
            const key = issue.file === bench.settingsFile ? bench.prefs.t('settings.resourceTitle') : issue.path;
            const entries = result.get(key) ?? [];
            entries.push(issue);
            result.set(key, entries);
        }
        return result;
    });
</script>

<Input
    class="mb-2 max-w-sm"
    aria-label={bench.prefs.t('panel.problems.filter')}
    placeholder={bench.prefs.t('panel.problems.filter')}
    bind:value={filter}
/>
{#each groups as [path, issues] (path)}
    <details open>
        <summary class="cursor-pointer py-1">{path} ({issues.length})</summary>
        {#each issues as issue}
            {@const Icon = icons[issue.severity]}
            <button
                class="flex w-full items-center gap-2 py-1 pl-4 text-left hover:bg-muted"
                onclick={() => bench.api.problems.select(issue)}
            >
                <Icon
                    size={14}
                    class={issue.severity === 'error'
                        ? 'text-red-400'
                        : issue.severity === 'warning'
                          ? 'text-amber-400'
                          : 'text-sky-400'}
                />
                <span>{issue.message}</span>
                <span class="ml-auto">{issue.line}:{issue.column ?? 1}</span>
            </button>
        {/each}
    </details>
{:else}
    <p>{bench.prefs.t('panel.problems.empty')}</p>
{/each}
