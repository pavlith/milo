<script lang="ts" generics="T">
    import type { Snippet } from "svelte";

    let {
        items, keyOf, isExpanded, header, branchChildren, footer, branchClass, indent = true, canExpand = () => true,
    }: {
        items: readonly T[];
        keyOf: (item: T) => string | number;
        isExpanded: (item: T) => boolean;
        canExpand?: (item: T) => boolean;
        header: Snippet<[T, boolean, string]>;
        branchChildren: Snippet<[T]>;
        footer?: Snippet<[T]>;
        branchClass?: string;
        indent?: boolean;
    } = $props();
    const id = $props.id();
</script>

{#each items as item (keyOf(item))}
    {@const expandable = canExpand(item)}
    {@const open = expandable && isExpanded(item)}
    {@const controls = id + "-" + encodeURIComponent(String(keyOf(item)))}
    <section class={branchClass}>
        {@render header(item, open, controls)}
        {#if expandable}
            <div id={controls} data-tree-branch class:indent hidden={!open}>
                {#if open}
                    {@render branchChildren(item)}
                {/if}
            </div>
        {/if}
        {@render footer?.(item)}
    </section>
{/each}

<style>
    section { min-inline-size: 0; }
    .indent { padding-inline-start: var(--milo-space-6); }
</style>
