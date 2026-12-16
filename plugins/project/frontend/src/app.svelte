<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import Sidebar from "./sidebar.svelte";
    import type { connect, ActiveResource } from "@milo-platform/plugin-ui";
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import Inspector from "./inspector.svelte";
    import Preferences from "../../shared/preferences.svelte";
    import TaskList from "../../shared/task-list.svelte";
    import TaskEditor from "../../shared/task-editor.svelte";
    import { taskClient } from "../../shared/client";
    import { translator } from "../../shared/i18n";

    let resources = $state.raw<readonly ActiveResource[]>([]);
    function onConnected(bridge: Awaited<ReturnType<typeof connect>>) {
        if (bridge.surface.kind === "view") bridge.onResources((items) => { resources = items; });
    }
</script>

<Surface {onConnected}>
    {#snippet children(bridge, locale)}
        {@const client = taskClient(bridge)}
        {@const t = translator(locale)}
        {#if bridge.surface.kind === "settings"}
            <Preferences {client} {locale} section={bridge.surface.section} onChanged={bridge.dataChanged} />
        {:else if bridge.surface.id === "pavlith.task.inspector"}
            <Inspector {bridge} {locale} resource={resources[0]?.id === "pavlith.task.editor" || resources[0]?.id === "pavlith.task.browser" ? resources[0].resource : undefined} />
        {:else if bridge.surface.kind === "view"}
            {@const active = resources.find(({ id }) => id === "pavlith.task.browser")?.resource}
            <Sidebar {client} {locale} {active} initialState={bridge.surfaceState} saveState={bridge.setSurfaceState} onDataChanged={bridge.onDataChanged} onRefresh={bridge.onRefresh}
                manageProjects={() => bridge.openSettings("pavlith.task.settings", "projects")} onChanged={bridge.dataChanged}
                onViewRemoved={(id) => bridge.closeResource("pavlith.task.browser", "view:" + id, "all")} />
        {:else if bridge.surface.id === "pavlith.task.browser"}
            {#key bridge.surface.resource}
                <TaskList {client} {locale} resource={bridge.surface.resource} onTitle={bridge.setResourceTitle} onDataChanged={bridge.onDataChanged} onChanged={bridge.dataChanged} onSelectEntity={bridge.setViewSelection} />
            {/key}
        {:else if bridge.surface.resource}
            {#key bridge.surface.resource}
                <TaskEditor {client} {locale} resource={bridge.surface.resource}
                onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle} onDataChanged={bridge.dataChanged} onExternalChange={bridge.onDataChanged} onRefresh={bridge.onRefresh}
                notify={(ok) => {
                    const key = ok ? "saved" : "actionFailed";
                    void bridge.notify({ severity: ok ? "success" : "error", title: t(key), titleMessage: { key } }).catch(() => {});
                }} />
            {/key}
        {/if}
    {/snippet}
    {#snippet loading()}<LoadingState class="plugin-page" message={translator("en")("loading")} />{/snippet}
    {#snippet failed()}<ErrorState class="plugin-page" message={translator("en")("failed")} />{/snippet}
</Surface>
