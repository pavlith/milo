<script lang="ts">
    import Sidebar from "./sidebar.svelte";
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import Inspector from "./inspector.svelte";
    import Preferences from "../../shared/preferences.svelte";
    import TaskList from "../../shared/task-list.svelte";
    import TaskEditor from "../../shared/task-editor.svelte";
    import { taskClient } from "../../shared/client";
    import { translator } from "../../shared/i18n";

</script>

<Surface feedback={{ loading: translator("en")("loading"), failed: translator("en")("failed"), class: "plugin-page" }}>
    {#snippet children(bridge, locale, context)}
        {@const { surface } = context}
        {@const client = taskClient(bridge)}
        {@const t = translator(locale)}
        {#if surface.kind === "settings" && surface.id === "pavlith.task.settings"}
            <Preferences {client} {locale} section={surface.section} onChanged={bridge.dataChanged} />
        {:else if surface.kind === "view" && surface.id === "pavlith.task.inspector"}
            <Inspector {bridge} {locale} resource={context.resources[0]?.id === "pavlith.task.editor" || context.resources[0]?.id === "pavlith.task.browser" ? context.resources[0].resource : undefined} />
        {:else if surface.kind === "view" && surface.id === "pavlith.task.sidebar"}
            {@const active = context.resources.find(({ id }) => id === "pavlith.task.browser")?.resource}
            <Sidebar {client} {locale} {active} initialState={bridge.surfaceState} saveState={bridge.setSurfaceState} onDataChanged={bridge.onVisibleDataChanged} onRefresh={bridge.onRefresh}
                manageProjects={() => bridge.openSettings("pavlith.task.settings", "projects")} onChanged={bridge.dataChanged}
                onViewRemoved={(id) => bridge.closeResource("pavlith.task.browser", "view:" + id, "all")} />
        {:else if surface.kind === "editor" && surface.id === "pavlith.task.browser"}
            {#key surface.resource}
                <TaskList {client} {locale} resource={surface.resource} onTitle={bridge.setResourceTitle} onDataChanged={bridge.onDataChanged} onChanged={bridge.dataChanged} onSelectEntity={bridge.setViewSelection} />
            {/key}
        {:else if surface.kind === "editor" && surface.id === "pavlith.task.editor" && surface.resource}
            {#key surface.resource}
                <TaskEditor {client} {locale} resource={surface.resource}
                onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle} onDataChanged={bridge.dataChanged} onExternalChange={bridge.onDataChanged} onRefresh={bridge.onRefresh}
                notify={(ok) => {
                    const key = ok ? "saved" : "actionFailed";
                    void bridge.notify({ severity: ok ? "success" : "error", title: t(key), titleMessage: { key } }).catch(() => {});
                }} />
            {/key}
        {/if}
    {/snippet}
</Surface>
