<script lang="ts">
    let { value, formatter }: { value: string | number | Date; formatter: Intl.DateTimeFormat } = $props();
    const date = $derived(value instanceof Date ? value : new Date(value));
    const valid = $derived(Number.isFinite(date.getTime()));
</script>

{#if valid}<time datetime={typeof value === "string" && /^\d{4}-\d{2}-\d{2}$/.test(value) ? value : date.toISOString()}>{formatter.format(date)}</time>{/if}
