<script lang="ts">
    import type { ComponentProps } from "svelte";
    import { NavigationItem } from "@milo-platform/ui/sidebar/navigation";
    import TreeToggle from "./tree-toggle.svelte";

    let { treeControls, treeExpanded, expandable = true, toggleLabel, toggle, ...props }:
        Omit<ComponentProps<typeof NavigationItem>, "leadingControl" | "expanded" | "controls"> & {
            treeControls: string;
            treeExpanded: boolean;
            expandable?: boolean;
            toggleLabel: string;
            toggle: () => void;
        } = $props();
</script>

<NavigationItem {...props} data-tree-node={treeControls}>
    {#snippet leadingControl()}
        {#if expandable}
            <TreeToggle expanded={treeExpanded} controls={treeControls} label={toggleLabel} {toggle} />
        {:else}
            <span class="leaf-spacer" aria-hidden="true"></span>
        {/if}
    {/snippet}
</NavigationItem>

<style>
    .leaf-spacer { display: block; inline-size: calc(var(--milo-control) - var(--milo-space-2)); }
</style>
