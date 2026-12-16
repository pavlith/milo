<script lang="ts">
    import type { Snippet } from "svelte";
    import "./settings.css";

    let { children, ref = $bindable(null) }: { children: Snippet; ref?: HTMLDivElement | null } = $props();
</script>

<div data-slot="settings-content" class="milo-settings-viewport scrollbar-thin" bind:this={ref}>
    <div class="milo-settings-content milo-settings-desktop">
        {@render children()}
    </div>
</div>
