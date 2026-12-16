<script lang="ts">
    import type { HTMLAttributes } from "svelte/elements";
    import { sidebarKeyboard } from "./sidebar-keyboard.ts";

    let { children, ref = $bindable(null), standalone, ...attributes }: HTMLAttributes<HTMLElement> & {
        ref?: HTMLElement | null;
        standalone?: boolean;
    } = $props();
</script>

<nav use:sidebarKeyboard {...attributes} class={["primary-sidebar", attributes.class]} class:standalone bind:this={ref}>
    {@render children?.()}
</nav>

<style>
    .primary-sidebar {
        display: flex;
        flex-direction: column;
        gap: var(--milo-space-2);
        min-inline-size: 0;
        padding: var(--milo-space-2);
        color: var(--sidebar-foreground);
        font-size: var(--milo-font-size);
    }
    .standalone {
        block-size: 100dvh;
        overflow: hidden auto;
        scrollbar-width: var(--milo-scrollbar-width);
    }
    .primary-sidebar :global([data-slot="sidebar-menu"]) {
        display: flex;
        flex-direction: column;
        gap: var(--milo-space-1);
        min-inline-size: 0;
        margin: 0;
        padding: 0;
        list-style: none;
    }
    .primary-sidebar :global(.sidebar-feedback) {
        padding: var(--milo-space-2) var(--milo-space-3);
        overflow-wrap: anywhere;
    }
</style>
