<script lang="ts">
    let { label }: { label: string } = $props();
</script>

<span>{label}</span>

<style>
    span {
        display: inline-block;
        padding-inline: var(--milo-space-3);
        border-radius: var(--milo-radius-control);
        background: var(--secondary);
        color: var(--secondary-foreground);
        font-size: var(--milo-text-caption);
    }
</style>
