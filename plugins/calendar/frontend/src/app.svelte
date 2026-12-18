<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { translator } from "../../shared/i18n";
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
    {#snippet failed()}<ErrorState message={translator("en")("failed")} />{/snippet}
    {#snippet loading()}<LoadingState message={translator("en")("loading")} />{/snippet}
</Surface>
