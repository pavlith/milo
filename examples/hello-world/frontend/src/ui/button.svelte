<script lang="ts">
    // The shadcn-svelte Button's default variant, with the props used by this example.
    import type { HTMLButtonAttributes } from "svelte/elements";
    import { tv } from "tailwind-variants";

    const button = tv({
        base: "inline-flex h-8 items-center justify-center rounded-md bg-primary px-3 text-sm font-medium text-primary-foreground hover:bg-primary/80 focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50",
    });
    let { children, type = "button", ...props }: HTMLButtonAttributes = $props();
</script>

<button {...props} {type} data-slot="button" class={button()}>
    {@render children?.()}
</button>
