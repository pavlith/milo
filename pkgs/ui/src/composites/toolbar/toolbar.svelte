<script lang="ts">
    import { navigateToolbar } from "./keyboard";
    import type { Snippet } from "svelte";
    import type { HTMLAttributes } from "svelte/elements";

    let {
        children,
        search,
        overflow,
        busy,
        variant = "default",
        keyboard = false,
        orientation = "horizontal",
        onkeydown,
        ...attributes
    }: HTMLAttributes<HTMLDivElement> & {
        children?: Snippet;
        search?: Snippet;
        overflow?: Snippet;
        busy?: boolean;
        /** Enable action navigation; provide an accessible name via aria-label. */
        keyboard?: boolean;
        orientation?: "horizontal" | "vertical";
        variant?: "default" | "chrome";
    } = $props();
</script>

<div
    {...attributes}
    class={["milo-toolbar", variant === "chrome" && "chrome", attributes.class]}
    role={keyboard ? "toolbar" : "group"}
    aria-busy={busy || undefined}
    aria-orientation={keyboard ? orientation : undefined}
    class:vertical={orientation === "vertical"}
    onkeydown={(event) => {
        onkeydown?.(event);
        if (keyboard) navigateToolbar(event, orientation);
    }}
>
    {@render children?.()}
    {#if search}<div class="search">{@render search()}</div>{/if}
    {@render overflow?.()}
</div>

<style>
    .milo-toolbar {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--milo-space-3);
    }
    .milo-toolbar:not(.chrome) {
        min-inline-size: 0;
    }
    .milo-toolbar:not(.chrome) > :global(*) {
        max-inline-size: 100%;
    }
    /* Fixed Workbench rails keep their native geometry and own their overflow. */
    .chrome {
        flex-wrap: nowrap;
        gap: var(--milo-toolbar-gap, var(--milo-space-2));
    }
    .vertical {
        flex-direction: column;
        align-items: stretch;
    }
    .search {
        flex: 1 1 12rem;
        min-inline-size: 0;
    }
    .milo-toolbar:not(.chrome) > :global([data-slot="button"]) {
        min-block-size: var(--milo-toolbar-control);
        white-space: normal;
        overflow-wrap: anywhere;
    }
</style>
