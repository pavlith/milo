<script lang="ts">
    import Transfer from "./transfer.svelte";
    import { ResourcePicker } from "@milo-platform/view/resources";
    import { dataFieldResources } from "./resources";
    import { openResourceReference } from "@milo-platform/plugin-ui/integrations";
    import { parseResourceRef } from "@milo-platform/plugin-ui/resource";
    import { knowledgeResources } from "../graph/resources";
    import { usePaneVisibility } from "@pavlith/ide/presentation/context";
    import { untrack } from "svelte";
    import { Database, Archive, Folder, Pencil, Trash2 } from "@lucide/svelte";
    import {
        PrimarySidebar,
        SidebarMenu,
        NavigationItem,
        SidebarSection,
        SidebarFeedback,
    } from "@milo-platform/ui/sidebar/navigation";
    import { Input } from "@milo-platform/ui/input";
    import { Select } from "@milo-platform/ui/select";
    import { Button } from "@milo-platform/ui/button";
    import type { Collection, CollectionDependencies, CollectionSchema, Group } from "@milo-platform/plugin-ui/data";
    import { useActions } from "@pavlith/ide/runtime/actions/context";
    import { t } from "$lib/i18n";
    import { dataClient, catalogRevision, invalidateDataCatalog } from "./client";
    import { openDataCollectionID, selectedCollection } from "./navigation";
    const actions = useActions();
    const resources = dataFieldResources(actions, true);
    let collections = $state.raw<Collection[]>([]),
        groups = $state.raw<Group[]>([]);
    let busy = $state(false),
        failed = $state(false),
        query = $state("");
    let name = $state(""),
        creation = $state<"group" | "collection">("collection"),
        groupID = $state("");
    let expanded = $state<Record<string, boolean>>({});
    let target = $state.raw<Collection>(),
        targetSchema = $state.raw<CollectionSchema>(),
        dependencies = $state.raw<CollectionDependencies>();
    let rename = $state(""),
        moveGroup = $state(""),
        deleting = $state(false),
        updating = $state(false);
    const paneVisible = usePaneVisibility();
    $effect(() => {
        if (paneVisible && !paneVisible()) return;
        $catalogRevision;
        const lifetime = new AbortController();
        busy = true;
        failed = false;
        untrack(
            () =>
                void (async () => {
                    try {
                        const all: Collection[] = [],
                            namespaces: Group[] = [];
                        let after = "";
                        do {
                            const page = await dataClient.listCollections({ after, limit: 100 }, lifetime.signal);
                            all.push(...page.items);
                            after = page.next ?? "";
                        } while (after && all.length < 10000);
                        after = "";
                        do {
                            const page = await dataClient.listGroups({ after, limit: 100 }, lifetime.signal);
                            namespaces.push(...page.items);
                            after = page.next ?? "";
                        } while (after && namespaces.length < 10000);
                        lifetime.signal.throwIfAborted();
                        collections = all;
                        groups = namespaces;
                        // Group membership is loaded lazily when editing a collection.
                    } catch {
                        if (!lifetime.signal.aborted) failed = true;
                    } finally {
                        if (!lifetime.signal.aborted) busy = false;
                    }
                })()
        );
        return () => lifetime.abort();
    });
    async function run(operation: () => Promise<unknown>) {
        if (updating) return;
        updating = true;
        failed = false;
        try {
            await operation();
            invalidateDataCatalog();
        } catch {
            failed = true;
        } finally {
            updating = false;
        }
    }
    async function create() {
        const id = crypto.randomUUID().replaceAll("-", "");
        if (creation === "group") await dataClient.createGroup({ id, name });
        else {
            const c = await dataClient.createCollection({ id, name });
            if (groupID)
                await dataClient.replaceSchema({
                    collectionId: id,
                    revision: c.revision,
                    groupId: groupID,
                    fields: [],
                });
            await open(id);
        }
        name = "";
    }
    async function open(collectionId: string) {
        await actions.invoke({ id: openDataCollectionID, args: { collectionId } }, "milo.data");
    }
    async function edit(c: Collection, remove = false) {
        try {
            const [schema, deps] = await Promise.all([
                dataClient.getSchema(c.id),
                dataClient.inspectDependencies(c.id),
            ]);
            target = schema.collection;
            targetSchema = schema;
            dependencies = deps;
            rename = schema.collection.name;
            moveGroup = schema.groupId ?? "";
            deleting = remove;
        } catch {
            failed = true;
        }
    }
    let visible = $derived(collections.filter((c) => c.name.toLocaleLowerCase().includes(query.toLocaleLowerCase())));
</script>

<PrimarySidebar aria-label={$t("data.title")}>
    <Input aria-label={$t("data.searchCollections")} placeholder={$t("data.searchCollections")} bind:value={query} />
    <details>
        <summary>{$t("data.create")}</summary>
        <div class="form">
            <Select bind:value={creation} aria-label={$t("data.create")}>
                <option value="collection">{$t("data.collection")}</option><option value="group">
                    {$t("data.group")}
                </option>
            </Select>
            <Input bind:value={name} placeholder={$t("data.name")} aria-label={$t("data.name")} maxlength={240} />
            {#if creation === "collection"}<Select bind:value={groupID} aria-label={$t("data.group")}>
                    <option value="">—</option>{#each groups as group}<option value={group.id}>
                            {group.name}
                        </option>{/each}
                </Select>{/if}
            <Button size="sm" disabled={updating || !name.trim()} onclick={() => void run(create)}>
                {$t("data.create")}
            </Button>
        </div>
    </details>
    <Transfer {collections} />
    {#if busy}<SidebarFeedback state="loading" message={$t("pane.loading")} />{/if}
    {#if failed}<SidebarFeedback state="error" message={$t("data.failed")} />{/if}
    <SidebarMenu>
        {#each visible.filter((c) => !c.archived && !c.groupId) as collection (collection.id)}<li>
                {@render item(collection)}
            </li>{/each}
    </SidebarMenu>
    <SidebarSection
        label={$t("data.groups")}
        expanded={expanded.groups ?? true}
        toggle={() => (expanded.groups = !(expanded.groups ?? true))}
    />
    {#if expanded.groups ?? true}<SidebarMenu>
            {#each groups as group}<li>
                    <NavigationItem
                        label={group.name}
                        onclick={() => (groupID = group.id)}
                        actionItems={[
                            {
                                id: "remove",
                                label: $t("data.deleteGroup"),
                                icon: Trash2,
                                run: () => void run(() => dataClient.deleteGroup(group.id)),
                            },
                        ]}
                    >
                        {#snippet icon()}<Folder />{/snippet}
                    </NavigationItem>
                    <SidebarMenu>
                        {#each visible.filter((c) => c.groupId === group.id && !c.archived) as collection (collection.id)}<li>
                                {@render item(collection)}
                            </li>{/each}
                    </SidebarMenu>
                </li>{/each}
        </SidebarMenu>{/if}
    <SidebarSection
        label={$t("data.archive")}
        expanded={expanded.archive ?? false}
        toggle={() => (expanded.archive = !expanded.archive)}
    />
    {#if expanded.archive}<SidebarMenu>
            {#each visible.filter((c) => c.archived) as collection (collection.id)}<li>
                    {@render item(collection)}
                </li>{/each}
        </SidebarMenu>{/if}
    <details><summary>{$t("data.providers")}</summary><ResourcePicker {...resources.picker} onPick={async ({provider,item}) => {
        try { const address=resources.address(provider,item.id);const ref=parseResourceRef(address); if(!ref)return; if(ref.owner==="milo.data")await open(ref.id.split(":")[0]);else await openResourceReference(knowledgeResources(actions),ref); }catch{failed=true;}
    }} /></details>
    {#if target && dependencies}
        <section class="form">
            <Input aria-label={$t("data.name")} bind:value={rename} disabled={updating} />
            <Select aria-label={$t("data.group")} bind:value={moveGroup} disabled={updating}>
                <option value="">—</option>{#each groups as group}<option value={group.id}>{group.name}</option>{/each}
            </Select>
            <small>
                {$t("data.dependencies")}: {dependencies.records} / {dependencies.incomingRelations} / {dependencies.computedDependents}
            </small>
            {#if deleting}
                <p>{$t("data.deleteWarning")}</p>
                <Button
                    size="sm"
                    disabled={updating || dependencies.incomingRelations > 0 || dependencies.computedDependents > 0}
                    onclick={() =>
                        void run(async () => {
                            await dataClient.deleteCollection({
                                collectionId: target!.id,
                                revision: target!.revision,
                                confirm: true,
                            });
                            target = undefined;
                        })}
                >
                    {$t("data.confirmDelete")}
                </Button>
            {:else}
                <Button
                    size="sm"
                    disabled={updating || !rename.trim()}
                    onclick={() =>
                        void run(async () => {
                            const updated = await dataClient.updateCollection({
                                collectionId: target!.id,
                                revision: target!.revision,
                                name: rename,
                                archived: target!.archived,
                            });
                            if (moveGroup !== (targetSchema?.groupId ?? ""))
                                await dataClient.replaceSchema({
                                    collectionId: updated.id,
                                    revision: updated.revision,
                                    groupId: moveGroup,
                                    fields: targetSchema!.fields,
                                });
                            target = undefined;
                        })}
                >
                    {$t("data.save")}
                </Button>
            {/if}
            <Button size="sm" variant="ghost" disabled={updating} onclick={() => (target = undefined)}>
                {$t("system.cancel")}
            </Button>
        </section>
    {/if}
</PrimarySidebar>
{#snippet item(collection: Collection)}
    <NavigationItem
        label={collection.name}
        selected={$selectedCollection === collection.id}
        disabled={updating}
        onclick={() => void open(collection.id)}
        contextMenu
        actionPolicy="overflow"
        overflowLabel={$t("data.actions")}
        actionItems={[
            { id: "rename", label: $t("data.renameMove"), icon: Pencil, run: () => void edit(collection) },
            {
                id: "archive",
                label: $t(collection.archived ? "data.restore" : "data.archive"),
                icon: Archive,
                run: () =>
                    void run(() =>
                        dataClient.updateCollection({
                            collectionId: collection.id,
                            revision: collection.revision,
                            name: collection.name,
                            archived: !collection.archived,
                        })
                    ),
            },
            { id: "delete", label: $t("data.delete"), icon: Trash2, run: () => void edit(collection, true) },
        ]}
    >
        {#snippet icon()}<Database />{/snippet}
    </NavigationItem>
{/snippet}

<style>
    .form {
        display: grid;
        min-inline-size: 0;
        gap: var(--milo-space-2);
        padding-block: var(--milo-space-2);
    }
    small {
        color: var(--muted-foreground);
    }
    p {
        overflow-wrap: anywhere;
    }
</style>
