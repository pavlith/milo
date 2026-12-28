<script lang="ts">
    import { dataFieldResources } from "./resources";
    import { useActions } from "@pavlith/ide/runtime/actions/context";
    import { untrack } from "svelte";
    import { DataExplorer } from "@milo-platform/view/data";
    import type { EditorRendererProps } from "@pavlith/ide/runtime/editors/registry";
    import { language } from "$lib/i18n";
    import { dataClient, catalogRevision, invalidateDataCatalog } from "./client";
    import type { DataSession } from "./session";
    import { selectedCollection } from "./navigation";
    let { tab, context }: EditorRendererProps = $props();
    const resources = dataFieldResources(useActions());
    const session = untrack(() => context.session as DataSession);
    const target = $derived((tab.resource ?? "").split(":"));
    $effect(() => {
        selectedCollection.set(target[0]);
    });
</script>

{#key tab.resource}
    <DataExplorer
        invalidation={$catalogRevision} client={dataClient}
        collectionId={target[0]} recordId={target[1]} {resources}
        locale={$language}
        session={session.state}
        ondirty={session.changed}
        onCatalogChange={invalidateDataCatalog}
    />
{/key}
