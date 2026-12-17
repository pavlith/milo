<script lang="ts">
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import Agenda from "../../shared/agenda.svelte";
    import Sidebar from "./sidebar.svelte";
    import {calendarClient} from "../../shared/client";
</script>
<Surface>
    {#snippet children(bridge,locale)}
        {@const client=calendarClient(bridge,bridge.dataChanged)}
        {#if bridge.surface.kind==="view"}
            <Sidebar {client} {locale} onDataChanged={bridge.onDataChanged} onRefresh={bridge.onRefresh}/>
        {:else}
            <Agenda {client} {locale} resource={bridge.surface.resource??"all"}/>
        {/if}
    {/snippet}
</Surface>
