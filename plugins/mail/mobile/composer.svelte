<script lang="ts">
    import type { EditorRendererProps } from "@milo-platform/workbench/editors/registry";
    import { getMobileContext } from "$lib/workbench/mobile/context";
    import Composer from "../shared/composer.svelte";
    import Connection from "./connection.svelte";
    let {tab}:EditorRendererProps=$props();
    const {runtime}=getMobileContext();
</script>
<Connection>
    {#snippet children(client,locale)}
        {#if tab.resource}<Composer {client} {locale} id={tab.resource} onDirty={(value)=>runtime.manager.setResourceDirty(tab,value)} mobile />{/if}
    {/snippet}
</Connection>
