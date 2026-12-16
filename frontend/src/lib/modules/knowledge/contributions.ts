import { Network } from "@lucide/svelte";
import { openResourceReference, resolveResources } from "@milo-platform/plugin-ui/integrations";
import { knowledgeResources } from "./resources";
import { searchKnowledge } from "./search";
import { knowledgeSearchItems, openSearchResourceID } from "./search-data";
import { parseResourceRef } from "@milo-platform/plugin-ui/resource";
import { createGraphSession } from "./graph-session";
import type { ContributionRegistry } from "@milo-platform/workbench/contributions";

export const knowledgeViewID = "milo.knowledge.view";
const openID = "milo.knowledge.open";
import { graphEditorID, openGraphID, globalGraphEditorID, openGlobalGraphID } from "./navigation";
export { graphEditorID, openGraphID, globalGraphEditorID, openGlobalGraphID } from "./navigation";

export function registerKnowledge(registry: ContributionRegistry, open: () => void, openGraph: (address?: string) => void | Promise<void>) {
    return registry.activate("milo.knowledge", (add) => {
        add("view", { id: knowledgeViewID, title: "knowledge.title", kind: "custom", region: "secondary", order: -90 }, {
            icon: Network,
            load: () => import("./inspector.svelte"),
        });
        add("editor", { id: graphEditorID, title: "knowledge.graph", kind: "resource", preview: false }, {
            icon: Network,
            load: () => import("./graph-editor.svelte"),
            describe: (resource) => parseResourceRef(resource) ? { title: "knowledge.graph" } : undefined,
            createSession: createGraphSession,
        });
        add("editor", { id: globalGraphEditorID, title: "knowledge.globalGraph", kind: "singleton", preview: false }, {
            icon: Network,
            load: () => import("./graph-editor.svelte"),
            createSession: createGraphSession,
        });
        add("action", { id: openGlobalGraphID, title: "knowledge.globalGraph" }, {
            icon: Network,
            available: ({ layer }) => layer !== "modal",
            run: () => openGraph(),
        });
        add("action", { id: openGraphID, title: "knowledge.graph", listed: false }, {
            icon: Network,
            available: ({ layer }) => layer !== "modal",
            validate: (args) => Object.keys(args).length === 1 && !!parseResourceRef(args.resource || ""),
            run: ({ resource }) => openGraph(resource),
        });
        add("action", { id: openSearchResourceID, title: "knowledge.openResource", listed: false }, {
            icon: Network,
            available: ({ layer }) => layer !== "modal",
            validate: (args) => Object.keys(args).length === 1 && !!parseResourceRef(args.resource || ""),
            run: async ({ resource }, signal) => {
                const ref = parseResourceRef(resource);
                if (!ref) throw Error("Invalid resource");
                const api = knowledgeResources(registry.actions);
                const [current] = await resolveResources(api, [ref], signal);
                if (current?.status !== "available") throw Error("Resource unavailable");
                await openResourceReference(api, ref, signal);
            },
        });
        add("searchProvider", {
            id: "milo.knowledge.search",
            label: "knowledge.searchSource",
            scope: "knowledge",
            order: -10,
            limit: 25,
            timeoutMS: 5000,
            debounceMS: 150,
        }, {
            query: async (query, limit, signal) => {
                const result = await searchKnowledge(query, limit, signal);
                return { items: knowledgeSearchItems(result, openGraphID).map(item => ({ ...item, icon: Network })),
                    partial: result.incomplete || result.truncated };
            },
        });
        add("searchProvider", {
            id: "milo.knowledge.graph-search",
            label: "knowledge.graphSearchSource",
            scope: "knowledge-graph",
            scopeOnly: true,
            order: -10,
            limit: 25,
            timeoutMS: 5000,
            debounceMS: 300,
        }, {
            query: async (query, limit, signal) => {
                const result = await searchKnowledge(query, limit, signal, true);
                return { items: knowledgeSearchItems(result, openGraphID).map(item => ({ ...item, icon: Network })),
                    partial: result.incomplete || result.truncated };
            },
        });
        add("action", { id: openID, title: "knowledge.open" }, {
            icon: Network,
            available: ({ layer }) => layer !== "modal",
            run: open,
        });
        add("headerAction", { id: "milo.knowledge.header", title: "knowledge.open", action: { id: openID }, order: 30 }, { icon: Network });
    });
}
