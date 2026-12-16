<script lang="ts">
    let { level, label }: { level: number; label: string } = $props();
</script>

<meter class="w-full accent-primary" min={0} max={1} value={level} aria-label={label}></meter>
