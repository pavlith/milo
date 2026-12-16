<script lang="ts">
    import type { Snippet } from "svelte";
    import "./settings.css";

    let { children, actions }: { children: Snippet; actions?: Snippet } = $props();
</script>

<div class="milo-settings-row">
    <div class="milo-settings-copy">{@render children()}</div>
    {#if actions}
        <div class="milo-settings-actions">{@render actions()}</div>
    {/if}
</div>
