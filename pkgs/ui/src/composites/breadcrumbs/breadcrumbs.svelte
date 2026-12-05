<script module lang="ts">
    export interface Breadcrumb {
        id: string;
        label: string;
        current?: boolean;
        navigate?: () => void;
    }
</script>

<script lang="ts">
    import Button from "../../components/button/button.svelte";

    let { label, items, collapsedLabel, collapseAfter = 0 }: {
        label: string;
        items: readonly Breadcrumb[];
        collapsedLabel?: string;
        collapseAfter?: number;
    } = $props();
    let collapsed = $derived(collapsedLabel && collapseAfter >= 2 && items.length > collapseAfter
        ? items.slice(1, items.length - collapseAfter + 1) : []);
</script>

{#snippet crumb(item: Breadcrumb)}
    {#if item.navigate}
        <Button variant="ghost" aria-current={item.current ? "page" : undefined} title={item.label} onclick={item.navigate}>
            <span class="label">{item.label}</span>
        </Button>
    {:else}
        <span class="label current" aria-current={item.current ? "page" : undefined} title={item.label}>{item.label}</span>
    {/if}
{/snippet}

<nav aria-label={label}>
    <ol>
        {#each items as item, index (item.id)}
            {#if index === 1 && collapsed.length}
                <li>
                    <span aria-hidden="true">/</span>
                    <details>
                        <summary title={collapsedLabel} aria-label={collapsedLabel}>…</summary>
                        <ol>
                            {#each collapsed as hidden (hidden.id)}<li>{@render crumb(hidden)}</li>{/each}
                        </ol>
                    </details>
                </li>
            {/if}
            {#if !collapsed.includes(item)}
                <li>
                    {#if index}<span aria-hidden="true">/</span>{/if}
                    {@render crumb(item)}
                </li>
            {/if}
        {/each}
    </ol>
</nav>

<style>
    ol { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-2); padding: 0; margin: 0; list-style: none; }
    li { display: flex; align-items: center; gap: var(--milo-space-2); min-inline-size: 0; max-inline-size: 100%; }
    li > :global(button) { min-inline-size: 0; }
    .label { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .current { font-weight: 600; }
    summary { cursor: pointer; min-block-size: var(--milo-control); align-content: center; }
</style>
