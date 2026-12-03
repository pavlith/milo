<script lang="ts">
    let { filled = false }: { filled?: boolean } = $props();
</script>
<svg width="16" height="16" viewBox="0 0 16 16" stroke="currentColor" fill={filled ? "currentColor" : "none"} stroke-width="1.25" stroke-linejoin="round" aria-hidden="true">
    <path d="m8 1.8 1.9 3.9 4.3.6-3.1 3 .7 4.3L8 11.6l-3.8 2 .7-4.3-3.1-3 4.3-.6L8 1.8Z"/>
</svg>
