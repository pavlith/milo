<script lang="ts">
    import type { HTMLButtonAttributes } from "svelte/elements";
    let { label, active, ...button }: Omit<HTMLButtonAttributes, "children" | "type"> & {
        label: string;
        active: boolean;
    } = $props();
</script>

<button type="button" aria-pressed={active} {...button}>{label}</button>
