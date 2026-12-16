<script lang="ts">
    let { value, emptyLabel }: { value: string | number | null | undefined; emptyLabel?: string } = $props();
    let empty = $derived(value == null || value === "");
</script>

<span class:empty title={empty ? undefined : String(value)} aria-label={empty ? emptyLabel : undefined}>{empty ? "—" : value}</span>

<style>
    span { display: block; min-inline-size: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
    .empty { color: var(--muted-foreground); }
</style>
