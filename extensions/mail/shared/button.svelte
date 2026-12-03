<script lang="ts">
    import type { Snippet } from "svelte";

    let {
        children,
        type = "button",
        class: classes,
        disabled,
        onclick,
        variant = "outline",
    }: {
        children?: Snippet;
        type?: "button" | "submit";
        class?: string;
        disabled?: boolean;
        onclick?: (event: MouseEvent) => unknown;
        variant?: "outline" | "primary" | "ghost";
    } = $props();
</script>

<button {type} {disabled} {onclick} data-slot="button" class={["mail-button", "mail-button-" + variant, classes]}>
    {@render children?.()}
</button>
