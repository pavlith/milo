<script lang="ts">
    import Button from "@milo-platform/ui/portable/button.svelte";
    import type { HTMLButtonAttributes } from "svelte/elements";

    let props: HTMLButtonAttributes & { variant?: "outline" | "primary" | "ghost"; size?: "default" | "icon" } = $props();
</script>

<Button {...props} />
