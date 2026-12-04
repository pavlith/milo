<script lang="ts">
    import type { HTMLButtonAttributes } from "svelte/elements";
    let { children, type = "button", class: classes, variant = "outline", size = "default", ...props }: HTMLButtonAttributes & {
        variant?: "outline" | "primary" | "ghost";
        size?: "default" | "icon";
    } = $props();
</script>
<button {...props} {type} data-slot="button" class={["milo-ui-button", "milo-ui-button-" + variant, size === "icon" && "milo-ui-icon-button", classes]}>
    {@render children?.()}
</button>
