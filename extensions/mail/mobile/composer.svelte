<script lang="ts">
    import type { EditorRendererProps } from "$lib/editors/registry";
    import Composer from "../shared/composer.svelte";
    import Connection from "./connection.svelte";
    let {tab}:EditorRendererProps=$props();
</script>
<Connection>
    {#snippet children(client,locale)}
        {#if tab.resource}<Composer {client} {locale} id={tab.resource} mobile />{/if}
    {/snippet}
</Connection>
