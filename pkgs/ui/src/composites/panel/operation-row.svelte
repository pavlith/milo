<script lang="ts">
    import type { Snippet } from "svelte";
    import Progress from "../../components/progress/progress.svelte";

    let { children, metadata, actions, details, leading, progress }: {
        children: Snippet;
        metadata?: Snippet;
        actions?: Snippet;
        details?: Snippet;
        leading?: Snippet;
        progress?: { label: string; value?: number; max?: number };
    } = $props();
</script>

<li class="operation">
    <div class="row">
        {#if leading}<div class="leading">{@render leading()}</div>{/if}
        <div class="main">
            {@render children()}
            {#if metadata}<div class="metadata">{@render metadata()}</div>{/if}
            {@render details?.()}
        </div>
        {#if actions}<div class="actions">{@render actions()}</div>{/if}
    </div>
    {#if progress}
        <div class="progress">
            <Progress
                aria-label={progress.label}
                value={progress.value}
                max={progress.max ?? 100}
                indeterminate={progress.value === undefined}
            />
        </div>
    {/if}
</li>

<style>
    .operation { display: flex; flex-direction: column; gap: var(--milo-space-3); padding-block: var(--milo-space-4); min-inline-size: 0; }
    .row { display: flex; flex-wrap: wrap; align-items: flex-start; gap: var(--milo-space-2) var(--milo-space-6); }
    .main { flex: 1 1 0; min-inline-size: min(100%, 8rem); overflow-wrap: anywhere; }
    .leading { flex: none; }
    .metadata { display: flex; flex-wrap: wrap; gap: 0 var(--milo-space-4); color: var(--muted-foreground); }
    .actions { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-4); max-inline-size: 100%; }
    .actions:empty { display: none; }
    .progress :global([data-slot="progress"]) { height: var(--milo-space-2); }
</style>
