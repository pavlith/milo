<script lang="ts">
    import Pluginsurface from "$lib/workbench/mobile/plugin-surface.svelte";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { Button } from "@milo-platform/ui/button";
    import Agenda from "../shared/agenda.svelte";
    import {calendarClient,owner} from "../shared/client";
    import {translator} from "../shared/i18n";
    import "../shared/calendar.css";
</script>
<Pluginsurface {owner}>
    {#snippet children(connection,locale)}
        {@const client=calendarClient(connection)}
        <Agenda {client} {locale}/>
    {/snippet}
    {#snippet loading(locale)}<LoadingState class="plugin-page" message={translator(locale)("loading")}/>{/snippet}
    {#snippet failed(locale,retry)}
        <ErrorState class="plugin-page" message={translator(locale)("failed")}>
            {#snippet action()}<Button variant="outline" onclick={retry}>{translator(locale)("retry")}</Button>{/snippet}
        </ErrorState>
    {/snippet}
</Pluginsurface>
