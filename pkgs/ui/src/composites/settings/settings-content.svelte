<script lang="ts">
    import type { Snippet } from "svelte";
    import "./settings.css";

    let { children, ref = $bindable(null), mobile = false, class: className }: { children: Snippet; ref?: HTMLDivElement | null; mobile?: boolean; class?: string } = $props();
</script>

<div data-slot="settings-content" class={[!mobile && "milo-settings-viewport scrollbar-thin", className]} bind:this={ref}>
    <div class={["milo-settings-content", !mobile && "milo-settings-desktop"]}>
        {@render children()}
    </div>
</div>
