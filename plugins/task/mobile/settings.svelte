<script lang="ts">
    import Pluginsurface from "$lib/workbench/mobile/plugin-surface.svelte";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import Preferences from "../shared/preferences.svelte";
    import { taskClient, owner } from "../shared/client";
    import { translator } from "../shared/i18n";
</script>
<Pluginsurface {owner}>
    {#snippet children(transport, locale)}
        <Preferences client={taskClient(transport)} {locale} mobile />
    {/snippet}
    {#snippet loading(locale)}<LoadingState message={translator(locale)("loading")} />{/snippet}
    {#snippet failed(locale)}<ErrorState message={translator(locale)("failed")} />{/snippet}
</Pluginsurface>
