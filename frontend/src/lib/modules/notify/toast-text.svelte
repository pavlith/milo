<script lang="ts">
    import { t } from "$lib/i18n";
    import { titleOf, type ActionTitle } from "@milo-platform/workbench/actions/registry";

    let { text, onclick }: { text: ActionTitle; onclick?: () => void } = $props();
</script>

{#if onclick}
    <button data-button {onclick} type="button">{titleOf(text, $t)}</button>
{:else}
    {titleOf(text, $t)}
{/if}
