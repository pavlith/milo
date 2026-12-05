<script lang="ts">
    import type { Snippet } from "svelte";
    let { title, children }: { title: string; children: Snippet } = $props();
    const id = $props.id();
</script>

<section class="mobile-section" aria-labelledby={id}>
    <h2 {id}>{title}</h2>
    <ul class="mobile-panel" role="list">
        {@render children()}
    </ul>
</section>
