<script lang="ts">
    import Button from "../../../sdk/typescript/ui/button.svelte";
    import type { ComponentProps } from "svelte";
    let props: ComponentProps<typeof Button> = $props();
</script>
<Button {...props} />
