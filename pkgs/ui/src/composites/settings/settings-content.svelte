<script lang="ts">
    import type { Snippet } from "svelte";
    import { focusSetting } from "./focus";
    import "./settings.css";

    let { children, focus, fallback, ref = $bindable(null), mobile = false, class: className }: { children: Snippet; focus?: string; fallback?: string; ref?: HTMLDivElement | null; mobile?: boolean; class?: string } = $props();
    $effect(() => {
        if (ref && focus && !mobile) return focusSetting(ref, focus, fallback);
    });
</script>

<div data-slot="settings-content" class={[!mobile && "milo-settings-viewport scrollbar-thin", className]} bind:this={ref}>
    <div class={["milo-settings-content", !mobile && "milo-settings-desktop"]}>
        {@render children()}
    </div>
</div>
