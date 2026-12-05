<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import type { EditorRendererProps } from "@milo-platform/workbench/editors/registry";
    import { getMobileContext } from "$lib/workbench/mobile/context";
    import ExtensionSurface from "$lib/workbench/mobile/extension-surface.svelte";
    import { Button } from "@milo-platform/ui/button";
    import TaskList from "../shared/task-list.svelte";
    import TaskEditor from "../shared/task-editor.svelte";
    import { taskClient, owner } from "../shared/client";
    import { translator } from "../shared/i18n";
    import "../shared/task.css";
    let { tab }: { tab?: EditorRendererProps["tab"] } = $props();
    const { runtime } = getMobileContext();
</script>

<ExtensionSurface {owner}>
    {#snippet children(transport, locale)}
        {@const client = taskClient(transport)}
        {#if tab?.resource}
            {@const current = tab}
            <TaskEditor {client} {locale} resource={current.resource ?? ""} mobile
                onDirty={(value) => runtime.manager.setResourceDirty(current, value)}
                onTitle={(value) => runtime.manager.setResourceTitle(current, value)} />
        {:else}
            <TaskList {client} {locale} mobile />
        {/if}
    {/snippet}
    {#snippet loading(locale)}<LoadingState class="plugin-page" message={translator(locale)("loading")} />{/snippet}
    {#snippet failed(locale, retry)}
        <ErrorState class="plugin-page" message={translator(locale)("failed")}>
            {#snippet action()}<Button variant="outline" onclick={retry}>{translator(locale)("retry")}</Button>{/snippet}
        </ErrorState>
    {/snippet}
</ExtensionSurface>
