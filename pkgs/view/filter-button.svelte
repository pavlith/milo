<script lang="ts">
    import Button from "@milo-platform/ui/portable/button.svelte";
    import type { HTMLButtonAttributes } from "svelte/elements";
    let { label, active, ...button }: Omit<HTMLButtonAttributes, "children" | "type"> & {
        label: string;
        active: boolean;
    } = $props();
</script>

<Button variant="ghost" aria-pressed={active} {...button}>{label}</Button>
