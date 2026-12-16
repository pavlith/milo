<script lang="ts">
    import type { Label, LabelColor } from "./client";
    let { labels }: { labels: readonly Label[] } = $props();
    const colors: Record<LabelColor, string> = { gray: "#888888", red: "#e05252", orange: "#dc983d", green: "#35a36b", blue: "#508ad8", purple: "#9b71db" };
</script>

{#if labels.length}
    <span class="task-labels">
        {#each labels as label (label.id)}
            <span class="task-label"><span class="task-label-dot" style:background-color={colors[label.color]} aria-hidden="true"></span>{label.name}</span>
        {/each}
    </span>
{/if}

<style>
    .task-labels { display: inline-flex; flex-wrap: wrap; gap: var(--milo-space-1); min-width: 0; }
    .task-label { display: inline-flex; align-items: center; gap: var(--milo-space-1); padding-inline: var(--milo-space-2); border-radius: var(--milo-radius-control); background: var(--secondary); color: var(--secondary-foreground); font-size: var(--milo-text-caption); overflow-wrap: anywhere; }
    .task-label-dot { width: .55em; height: .55em; flex: none; border-radius: 50%; }
</style>
