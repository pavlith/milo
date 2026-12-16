<script lang="ts">
    import { t } from "$lib/i18n";
    import { titleOf, type ActionTitle } from "@milo-platform/workbench/actions/registry";

    let { text, source, onclick }: { text?: ActionTitle; source?: ActionTitle; onclick?: () => void } = $props();
</script>

{#if onclick && text}
    <button data-button {onclick} type="button">{titleOf(text, $t)}</button>
{:else}
    {#if text}<span class="block whitespace-pre-wrap wrap-anywhere">{titleOf(text, $t)}</span>{/if}
    {#if source}<span class="block text-muted-foreground text-xs wrap-anywhere">{titleOf(source, $t)}</span>{/if}
{/if}
