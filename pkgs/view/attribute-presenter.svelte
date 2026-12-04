<script lang="ts">
    import type { Snippet } from "svelte";
    let { label, value }: { label: string; value: Snippet } = $props();
</script>

<div>
    <dt>{label}</dt>
    <dd>{@render value()}</dd>
</div>
