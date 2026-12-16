<script lang="ts">
    import type { ComponentProps, Snippet } from "svelte";
    import { ContentHeader } from "@milo-platform/ui/section";
    import ColumnManager from "./column-manager.svelte";

    let { label, columns, filters, sort, view, actions: extra, bulk }: {
        label: string;
        columns?: ComponentProps<typeof ColumnManager>;
        filters?: Snippet;
        sort?: Snippet;
        view?: Snippet;
        actions?: Snippet;
        bulk?: Snippet;
    } = $props();
</script>

{#if filters || columns || sort || view || extra}
    <ContentHeader {label}>
        {#snippet actions()}
            {@render filters?.()}
            {#if columns}<ColumnManager {...columns} />{/if}
            {@render sort?.()}
            {@render view?.()}
            {@render extra?.()}
        {/snippet}
    </ContentHeader>
{/if}
{@render bulk?.()}
