<script lang="ts">
    let { label }: { label: string } = $props();
</script>

<span>{label}</span>

<style>
    span {
        display: inline-block;
        box-sizing: border-box;
        max-inline-size: 100%;
        overflow-wrap: anywhere;
        padding-inline: var(--milo-space-3);
        border-radius: var(--milo-radius-control);
        background: var(--secondary);
        color: var(--secondary-foreground);
        font-size: var(--milo-text-caption);
    }
</style>
