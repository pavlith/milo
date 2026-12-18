<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import type { HTMLButtonAttributes } from "svelte/elements";

    let { label, children, ...attributes }: HTMLButtonAttributes & {
        label: string;
    } = $props();
</script>

<Button {...attributes} variant="ghost" size="icon-xs" aria-label={label} title={attributes.title ?? label}>
    {@render children?.()}
</Button>
