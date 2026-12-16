<script lang="ts">
    import type { ComponentProps } from "svelte";
    import NavigationItem from "./navigation-item.svelte";

    let { expanded, toggle, controls, children, ...props }: Omit<ComponentProps<typeof NavigationItem>,
        "variant" | "selected" | "onclick" | "expanded" | "leadingControl"> & {
        expanded: boolean;
        toggle: () => void;
    } = $props();
    const id = $props.id();
</script>

<NavigationItem {...props} variant="section" {expanded} controls={controls ?? id}
    onclick={toggle} {children} />
