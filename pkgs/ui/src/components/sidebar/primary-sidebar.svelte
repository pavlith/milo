<script lang="ts">
    import type { Snippet } from "svelte";
    import type { HTMLAttributes } from "svelte/elements";
    import { sidebarKeyboard } from "./sidebar-keyboard.ts";

    let {
        children,
        footer,
        onscroll,
        ref = $bindable(null),
        standalone,
        compactRows = false,
        ...attributes
    }: HTMLAttributes<HTMLElement> & {
        ref?: HTMLElement | null;
        standalone?: boolean;
        compactRows?: boolean;
        footer?: Snippet;
    } = $props();
</script>

<nav use:sidebarKeyboard {...attributes} class={["primary-sidebar", attributes.class]} class:standalone class:compact-rows={compactRows}>
    <div class="sidebar-content" bind:this={ref} {onscroll}>{@render children?.()}</div>
    {#if footer}<div class="sidebar-footer">{@render footer()}</div>{/if}
</nav>

<style>
    .primary-sidebar {
        display: flex;
        flex-direction: column;
        box-sizing: border-box;
        container: milo-primary-sidebar / inline-size;
        inline-size: 100%;
        min-inline-size: 0;
        gap: var(--milo-sidebar-group-gap);
        padding: var(--milo-sidebar-inset);
        color: var(--sidebar-foreground);
        font-size: var(--milo-font-size);
    }
    .compact-rows {
        --milo-sidebar-row: calc(var(--milo-menu-row) + var(--milo-space-1));
        --milo-sidebar-tree-padding: 0px;
        --milo-sidebar-label-gap: var(--milo-space-2);
        --milo-sidebar-row-padding: var(--milo-space-2);
        --milo-sidebar-indent: var(--milo-space-3);
        --milo-sidebar-row-gap: 0px;
    }
    .standalone {
        block-size: 100dvh;
        overflow: hidden;
        scrollbar-width: var(--milo-scrollbar-width);
    }
    .sidebar-content {
        display: flex;
        flex-direction: column;
        gap: var(--milo-sidebar-group-gap);
        min-block-size: 0;
        min-inline-size: 0;
        flex: 1;
        overflow: hidden auto;
        scrollbar-width: var(--milo-scrollbar-width);
    }
    .sidebar-footer {
        flex: none;
        min-inline-size: 0;
    }
    .primary-sidebar :global([data-slot="sidebar-menu"]) {
        display: flex;
        flex-direction: column;
        gap: var(--milo-sidebar-row-gap);
        min-inline-size: 0;
        margin: 0;
        padding: 0;
        list-style: none;
    }
    .primary-sidebar :global([data-slot="sidebar-menu"] > li) {
        min-inline-size: 0;
    }
    .primary-sidebar :global(.sidebar-feedback) {
        min-inline-size: 0;
        margin: 0;
        padding: var(--milo-space-2) var(--milo-sidebar-row-padding);
        font-size: var(--milo-text-caption);
        overflow-wrap: anywhere;
    }
    /* Respond to the actual pane width, not the desktop/window width. */
    @container milo-primary-sidebar (max-width: 224px) {
        .primary-sidebar > :global(*) {
            --milo-sidebar-row-padding: var(--milo-space-2);
            --milo-sidebar-label-gap: var(--milo-space-2);
            --milo-sidebar-indent: var(--milo-space-4);
        }
    }
</style>
