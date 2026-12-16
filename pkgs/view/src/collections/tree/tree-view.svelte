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
    section + section { margin-block-start: var(--milo-sidebar-row-gap); }
    .indent {
        min-inline-size: 0;
        padding-block-start: var(--milo-sidebar-row-gap);
        padding-inline-start: clamp(0px, calc(100% - var(--milo-sidebar-branch-min)), var(--milo-sidebar-indent));
    }
</style>
