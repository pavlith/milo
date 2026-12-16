<script lang="ts">
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import type { connect, ActiveResource } from "@milo-platform/plugin-ui";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import Sidebar from "./sidebar.svelte";
    import Editor from "./editor.svelte";
    import { documentClient, owner } from "./client";
    import { translator } from "./i18n";

    let resources = $state.raw<readonly ActiveResource[]>([]);
    function onConnected(bridge: Awaited<ReturnType<typeof connect>>) {
        if (bridge.surface.kind === "view") bridge.onResources(items => { resources = items; });
    }
</script>

<Surface {onConnected}>
    {#snippet children(bridge, locale)}
        {@const client = documentClient(bridge)}
        {#if bridge.surface.kind === "view"}
            <Sidebar {client} {locale} active={resources.find(item => item.id === owner + ".editor")?.resource}
                onDataChanged={bridge.onDataChanged} onRefresh={bridge.onRefresh} />
        {:else if bridge.surface.resource}
            {@const resource = bridge.surface.resource}
            {#key resource}
                <Editor {client} {locale} {resource} onResourceAnchor={bridge.onResourceAnchor} onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle}
                    onChanged={bridge.dataChanged} onCanonicalize={bridge.canonicalizeResource}
                    onClose={(current) => bridge.closeResource(owner + ".editor", current)} />
            {/key}
        {/if}
    {/snippet}
    {#snippet loading()}<LoadingState message={translator("en")("loading")} />{/snippet}
    {#snippet failed()}<ErrorState message={translator("en")("failed")} />{/snippet}
</Surface>
