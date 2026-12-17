<script lang="ts">
    let { lines }: { lines: readonly string[] } = $props();
</script>

<div role="log" class="whitespace-pre-wrap break-words font-mono">
    {#each lines as line}<p>{line}</p>{/each}
</div>
