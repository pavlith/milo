<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { NavigationItem, PrimarySidebar, SidebarMenu } from "@milo-platform/ui/sidebar/navigation";
    import ListTodo from "@lucide/svelte/icons/list-todo";
    import Circle from "@lucide/svelte/icons/circle";
    import CircleDot from "@lucide/svelte/icons/circle-dot";
    import CircleCheck from "@lucide/svelte/icons/circle-check";
    import type { connect, ActiveResource } from "@milo-platform/plugin-ui";
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import Inspector from "./inspector.svelte";
    import Preferences from "../../shared/preferences.svelte";
    import TaskList from "../../shared/task-list.svelte";
    import TaskEditor from "../../shared/task-editor.svelte";
    import { statuses, taskClient } from "../../shared/client";
    import { translator } from "../../shared/i18n";

    let resources = $state.raw<readonly ActiveResource[]>([]);
    const statusIcons = { todo: Circle, doing: CircleDot, done: CircleCheck };
    function onConnected(bridge: Awaited<ReturnType<typeof connect>>) {
        if (bridge.surface.kind === "view") bridge.onResources((items) => { resources = items; });
    }
</script>

<Surface {onConnected}>
    {#snippet children(bridge, locale)}
        {@const client = taskClient(bridge)}
        {@const t = translator(locale)}
        {#if bridge.surface.kind === "settings"}
            <Preferences {client} {locale} onChanged={bridge.dataChanged} />
        {:else if bridge.surface.id === "pavlith.task.inspector"}
            <Inspector {bridge} {locale} resource={resources[0]?.resource} />
        {:else if bridge.surface.kind === "view"}
            {@const active = resources.find(({ id }) => id === "pavlith.task.browser")?.resource}
            <PrimarySidebar standalone aria-label={t("title")}>
                <SidebarMenu>
                    <li>
                        <NavigationItem label={t("all")} selected={active === "all"} onclick={() => client.browse()}>
                            {#snippet icon()}<ListTodo aria-hidden="true" />{/snippet}
                        </NavigationItem>
                    </li>
                    {#each statuses as status (status)}
                        {@const Icon = statusIcons[status]}
                        <li>
                            <NavigationItem label={t(status)} selected={active === status} onclick={() => client.browse(status)}>
                                {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
                            </NavigationItem>
                        </li>
                    {/each}
                </SidebarMenu>
            </PrimarySidebar>
        {:else if bridge.surface.id === "pavlith.task.browser"}
            <TaskList {client} {locale} resource={bridge.surface.resource} onTitle={bridge.setResourceTitle} onDataChanged={bridge.onDataChanged} />
        {:else if bridge.surface.resource}
            <TaskEditor {client} {locale} resource={bridge.surface.resource}
                onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle} onDataChanged={bridge.dataChanged}
                notify={(ok) => { void bridge.notify({ severity: ok ? "success" : "error", title: t(ok ? "saved" : "actionFailed") }).catch(() => {}); }} />
        {/if}
    {/snippet}
    {#snippet loading()}<LoadingState class="plugin-page" message={translator("en")("loading")} />{/snippet}
    {#snippet failed()}<ErrorState class="plugin-page" message={translator("en")("failed")} />{/snippet}
</Surface>
