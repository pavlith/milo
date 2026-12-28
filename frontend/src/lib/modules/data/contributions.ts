import { Database } from "@lucide/svelte";
import type { ContributionRegistry } from "@pavlith/ide/runtime/contributions";
import { Events } from "@wailsio/runtime";
import { MiloDataChanged } from "../../../../bindings/events";
import { dataClient, invalidateDataCatalog } from "./client";
import { validDataResource, dataActivityID, dataEditorID, openDataCollectionID } from "./navigation";
import { createDataSession } from "./session";
export function registerData(
    registry: ContributionRegistry,
    open: () => void,
    openCollection: (id: string) => Promise<void>
) {
    const off = Events.On(MiloDataChanged,invalidateDataCatalog);
    const dispose = registry.activate("milo.data", (add) => {
        add("activity", { id: dataActivityID, title: "data.title", order: 65 }, { icon: Database });
        add(
            "view",
            {
                id: "milo.data.sidebar",
                title: "data.title",
                kind: "custom",
                region: "primary",
                activity: dataActivityID,
                movable: false,
                fill: true,
            },
            { icon: Database, load: () => import("./sidebar.svelte") }
        );
        add(
            "editor",
            { id: dataEditorID, title: "data.title", kind: "resource", preview: false },
            {
                icon: Database,
                load: () => import("./editor.svelte"),
                createSession: createDataSession,
                describe: (resource) => (validDataResource(resource) ? { title: "data.collection" } : undefined),
            }
        );
        add(
            "action",
            { id: "milo.data.open", title: "data.title" },
            { icon: Database, available: ({ layer }) => layer !== "modal", run: open }
        );
        add(
            "action",
            { id: openDataCollectionID, title: "data.openCollection", listed: false },
            {
                icon: Database,
                validate: (args) => Object.keys(args).length === 1 && validDataResource(args.collectionId ?? ""),
                run: ({ collectionId }) => openCollection(collectionId),
            }
        );
        add(
            "searchProvider",
            {
                id: "milo.data.search",
                label: "data.title",
                scope: "data",
                order: 10,
                limit: 25,
                timeoutMS: 5000,
                debounceMS: 150,
            },
            {
                query: async (query, limit, signal) => {
                    const items = [];
                    let after = "";
                    for (let page = 0; page < 10; page++) {
                        const result = await dataClient.listCollections({ after, limit: 100 }, signal);
                        for (const c of result.items)
                            if (!c.archived && c.name.toLocaleLowerCase().includes(query.toLocaleLowerCase())) {
                                items.push({
                                    id: c.id,
                                    title: c.name,
                                    icon: Database,
                                    action: { id: openDataCollectionID, args: { collectionId: c.id } },
                                });
                                if (items.length >= limit) return { items, partial: true };
                            }
                        if (!result.next) return { items, partial: false };
                        after = result.next;
                    }
                    return { items, partial: true };
                },
            }
        );
    });
    return async () => { off(); await dispose(); };
}
