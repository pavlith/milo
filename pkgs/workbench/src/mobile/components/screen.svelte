<script lang="ts">
    import type { Snippet } from "svelte";
    let { fullScreen, children }: { fullScreen: boolean; children: Snippet } = $props();
</script>

<main class="mobile-screen" data-full-screen={fullScreen || undefined}>
    <div class="mobile-content">
        {@render children()}
    </div>
</main>
