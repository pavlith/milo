<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { NavigationItem } from "@milo-platform/ui/sidebar/navigation";
    import type { connect, ActiveResource } from "@milo-platform/plugin-ui";
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import { Button } from "@milo-platform/ui/button";
    import TaskList from "../../shared/task-list.svelte";
    import TaskEditor from "../../shared/task-editor.svelte";
    import { statuses, taskClient } from "../../shared/client";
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
        {#if bridge.surface.kind === "view"}
            {@const active = resources.find(({ id }) => id === "pavlith.task.browser")?.resource}
            <nav class="plugin-page plugin-stack" aria-label={t("title")}>
                <NavigationItem label={t("all")} selected={active === "all"} onclick={() => client.browse()} />
                {#each statuses as status (status)}
                    <NavigationItem label={t(status)} selected={active === status} onclick={() => client.browse(status)} />
                {/each}
                <Button variant="primary" onclick={() => client.create()}>{t("new")}</Button>
            </nav>
        {:else if bridge.surface.id === "pavlith.task.browser"}
            <TaskList {client} {locale} resource={bridge.surface.resource} onTitle={bridge.setResourceTitle} />
        {:else if bridge.surface.resource}
            <TaskEditor {client} {locale} resource={bridge.surface.resource}
                onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle} />
        {/if}
    {/snippet}
    {#snippet loading()}<LoadingState class="plugin-page" message={translator("en")("loading")} />{/snippet}
    {#snippet failed()}<ErrorState class="plugin-page" message={translator("en")("failed")} />{/snippet}
</Surface>
