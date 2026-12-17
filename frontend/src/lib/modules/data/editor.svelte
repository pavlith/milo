<script lang="ts">
    import { dataFieldResources } from "./resources";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import { untrack } from "svelte";
    import { DataExplorer } from "@milo-platform/view/data";
    import type { EditorRendererProps } from "@milo-platform/workbench/editors/registry";
    import { language } from "$lib/i18n";
    import { dataClient, catalogRevision, invalidateDataCatalog } from "./client";
    import type { DataSession } from "./session";
    import { selectedCollection } from "./navigation";
    let { tab, context }: EditorRendererProps = $props();
    const resources = dataFieldResources(useActions());
    const session = untrack(() => context.session as DataSession);
    $effect(() => {
        selectedCollection.set(tab.resource ?? "");
    });
</script>

{#key tab.resource}
    <DataExplorer
        invalidation={$catalogRevision} client={dataClient}
        collectionId={tab.resource ?? ""}
        locale={$language}
        session={session.state}
        ondirty={session.changed}
        onCatalogChange={invalidateDataCatalog}
    />
{/key}
