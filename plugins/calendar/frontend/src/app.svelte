<script lang="ts">
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import Agenda from "../../shared/agenda.svelte";
    import Sidebar from "./sidebar.svelte";
    import { calendarClient, agendaEditor, owner } from "../../shared/client";
    import { translator } from "../../shared/i18n";
</script>

<Surface feedback={{ loading: translator("en")("loading"), failed: translator("en")("failed") }}>
    {#snippet children(bridge, locale, { resources, surface })}
        {@const client = calendarClient(bridge, bridge.dataChanged)}
        {#if surface.kind === "view" && surface.id === owner + ".sidebar"}
            <Sidebar {bridge} {client} {locale}
                active={resources.find((item) => item.id === agendaEditor)?.resource} />
        {:else if surface.kind === "editor" && surface.id === agendaEditor}
            <Agenda {client} {locale} resource={surface.resource} onDirty={bridge.setResourceDirty}
                onDataChanged={bridge.onDataChanged} />
        {/if}
    {/snippet}
</Surface>
