<script lang="ts">
    let { class: className }: { class?: string } = $props();
</script>

<span class={className} aria-hidden="true"></span>

<style>
    span { border-inline-start: var(--milo-border-width) solid var(--border); block-size: var(--milo-icon-size); }
</style>
