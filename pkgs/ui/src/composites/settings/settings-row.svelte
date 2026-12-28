<script lang="ts">
    import type { Snippet } from "svelte";
    import "./settings.css";

    let { children, actions, fieldID, compact }: { children: Snippet; actions?: Snippet; fieldID?: string; compact?: boolean } = $props();
</script>

<div class={compact ? "min-w-0" : "milo-settings-row"} data-setting={fieldID}>
    <div class={compact ? "sr-only" : "milo-settings-copy"}>{@render children()}</div>
    {#if actions}
        <div class={compact ? "min-w-0" : "milo-settings-actions"}>{@render actions()}</div>
    {/if}
</div>
