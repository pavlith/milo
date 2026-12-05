<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import type { HTMLButtonAttributes } from "svelte/elements";

    let { variant = "outline", ...props }: HTMLButtonAttributes & { variant?: "outline" | "primary" | "ghost"; size?: "default" | "icon" } = $props();
</script>

<Button {variant} {...props} />
