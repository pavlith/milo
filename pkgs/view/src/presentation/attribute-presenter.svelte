<script lang="ts">
    import type { Snippet } from "svelte";
    let { label, value, text }: { label: string; value?: Snippet; text?: string | number } = $props();
</script>

<div>
    <dt>{label}</dt>
    <dd>{#if value}{@render value()}{:else}{text}{/if}</dd>
</div>
