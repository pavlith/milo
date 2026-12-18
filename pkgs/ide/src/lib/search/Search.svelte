<script lang="ts">
    import { onMount } from 'svelte';
    import { Button } from '@milo-platform/ui/button';
    import SearchInput from '../components/forms/SearchInput.svelte';
    import type { WorkbenchState } from '../workbench/state.svelte';

    let input: { focus: () => void };
    onMount(() => input.focus());

    let { bench }: { bench: WorkbenchState } = $props();
    const t = (key: string) => bench.prefs.t(key);
    let search = $derived(bench.search);
    const replace = () => bench.replaceAllMatches();
</script>

<div class="space-y-2 p-3">
    <div class="flex items-center justify-between">
        <h2>{t('sidebar.search.title')}</h2>
        <Button
            size="xs"
            variant="ghost"
            aria-pressed={search.showReplace}
            onclick={() => search.toggleMode()}
        >
            {t('sidebar.replace.placement')}
        </Button>
        <Button size="xs" variant="ghost" onclick={() => search.reset()}>{t('toolbar.clearAll')}</Button>
    </div>
    <SearchInput
        bind:this={input}
        bind:value={search.query}
        bind:replacement={search.replacement}
        showReplace={search.showReplace}
        label={t('sidebar.search.title')}
        clearLabel={t('toolbar.clearAll')}
        replaceLabel={t('sidebar.replace.placement')}
        onreplace={() => {
            if (bench.matches.length && !bench.changing) void replace();
        }}
    />
    {#each [['exact', 'search.matchCase'], ['whole', 'search.matchWholeWord'], ['regex', 'search.useRegularExpression'], ['preserve', 'search.preserveCase']] as option}
        {@const key = option[0] as 'exact' | 'whole' | 'regex' | 'preserve'}
        <label class="flex items-center gap-2">
            <input type="checkbox" bind:checked={search[key]} />{t(option[1])}
        </label>
    {/each}
    {#if search.showReplace}<Button
            size="sm"
            variant="outline"
            onclick={replace}
            disabled={!bench.matches.length || bench.changing}
        >
            {t('search.replaceAll')}
        </Button>
    {/if}
    {#if search.validation}<p role="status">{search.validation.text}</p>{/if}
    {#if search.query && !search.pattern}<p role="alert">{t('sidebar.search.invalidExpression')}</p>{/if}
</div>
{#if search.query}
    <p class="px-3 py-1 text-[color:var(--muted-foreground)]">
        {bench.matches.length} matching lines
    </p>
    {#each bench.matches as match}
        <button
            class="block w-full px-3 py-2 text-left hover:bg-muted"
            onclick={() => bench.selectSearchMatch(match)}
        >
            <div class="truncate text-[color:var(--primary)]">
                {match.file.path}:{match.line}
            </div>
            <div class="truncate font-mono">{match.text}</div>
        </button>
    {/each}
{/if}

<style>
    h2 {
        font-size: 11px;
        text-transform: uppercase;
        letter-spacing: 0.08em;
    }
</style>
