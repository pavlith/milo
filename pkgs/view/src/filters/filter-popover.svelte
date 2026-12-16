<script lang="ts">
    import type { Snippet } from "svelte";
    import FilterIcon from "@lucide/svelte/icons/list-filter";
    import { buttonVariants } from "@milo-platform/ui/button";
    import * as Popover from "@milo-platform/ui/popover";

    let { label, count = 0, open = $bindable(false), ref = $bindable<HTMLButtonElement | null>(null),
        children, class: className }: {
        label: string;
        count?: number;
        open?: boolean;
        ref?: HTMLButtonElement | null;
        children: Snippet;
        class?: string;
    } = $props();
    const accessibleLabel = $derived(label + (count ? " (" + count + ")" : ""));
</script>

<Popover.Root bind:open>
    <Popover.Trigger bind:ref class={buttonVariants({ variant: "ghost", size: "icon", class: "directory-filter-trigger" })}
        data-active={count > 0 || undefined} aria-label={accessibleLabel} title={label}>
        <FilterIcon aria-hidden="true" />
        {#if count}<span class="filter-dot" aria-hidden="true"></span>{/if}
    </Popover.Trigger>
    <Popover.Content align="end" class={["directory-filter-popover", className].filter(Boolean).join(" ")} aria-label={label}>
        {@render children()}
    </Popover.Content>
</Popover.Root>

<style>
    :global(.directory-filter-trigger) { position: relative; }
    :global(.directory-filter-trigger[data-active]) { background: var(--selection); color: var(--selection-foreground); }
    .filter-dot { position: absolute; inset-block-start: var(--milo-space-1); inset-inline-end: var(--milo-space-1);
        inline-size: .35rem; block-size: .35rem; border-radius: var(--milo-radius-pill); background: currentColor; }
    :global(.directory-filter-popover) { box-sizing: border-box; inline-size: min(18rem, calc(100vw - 1rem));
        max-block-size: var(--bits-popover-content-available-height, 70vh); overflow: auto; }
    :global(.directory-filter-popover) :global(label > span) { color: var(--muted-foreground); }
    :global(.directory-filter-popover) :global(select), :global(.directory-filter-popover) :global(.milo-ui-segmented) { inline-size: 100%; }
</style>
