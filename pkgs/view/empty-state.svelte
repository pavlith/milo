<script lang="ts">
    import type { HTMLAttributes } from "svelte/elements";

    let { message, ...attributes }: Omit<HTMLAttributes<HTMLParagraphElement>, "children"> & {
        message: string;
    } = $props();
</script>

<p {...attributes}>{message}</p>
