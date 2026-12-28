import { nativePlugins } from "$lib/platform/plugins";
import type { Capability, PluginIntegrations, ReferenceProviderInfo } from "@milo-platform/plugin-ui/integrations";
import { pluginIntegrations } from "@milo-platform/plugin-ui/integrations";
import {
    parseResourceNeighborPage,
    parseResourceRef,
    resourceRelationKey,
    resourceRelationsMethod,
    resourceURI,
    validResourceNeighborQuery,
    type ResourceNeighborQuery,
} from "@milo-platform/plugin-ui/resource";
import type { ActionRegistry } from "@pavlith/ide/runtime/actions/registry";
import { KnowledgeSearchTitles } from "../../../../bindings/github.com/pavlith/milo/desktop/host";
import { dataClient } from "../data/client";
import { dataTarget, openDataCollectionID } from "../data/navigation";
import { resolveIntegration } from "../plugins/integrations";

export function knowledgeResources(actions: ActionRegistry) {
    const base = pluginIntegrations(async <T>(method: string, params: object, signal?: AbortSignal): Promise<T> => {
        const lifetime = signal ?? new AbortController().signal;
        lifetime.throwIfAborted();
        const server = await nativePlugins.connect();
        lifetime.throwIfAborted();
        const reply = await server.ResourceRequest(method, JSON.stringify(params)).cancelOn(lifetime);
        lifetime.throwIfAborted();
        if (reply.error) throw Error("Resource request failed");
        const value: unknown = JSON.parse(reply.json);
        if (method === "integration.call") {
            return (await resolveIntegration(server, value, lifetime, (ref, owner) =>
                actions.invoke(ref, owner, { signal: lifetime })
            )) as T;
        }
        return value as T;
    });
    const nativeTypes = ["collection", "record", "view"];
    return {
        ...base,
        discoverReferences: async (signal) => [
            ...(await base.discoverReferences(signal)),
            ...nativeTypes.map(
                (type) =>
                    ({
                        owner: "milo.data",
                        type,
                        operations: ["search", "open", "resolve", "preview"],
                        presentation: { title: { en: "Data " + type, ru: "Данные: " + type }, icon: "table" },
                    }) as ReferenceProviderInfo
            ),
        ],
        resolveResources: async (refs, signal) => {
            const native = refs.filter((ref) => ref.owner === "milo.data"),
                external = refs.filter((ref) => ref.owner !== "milo.data");
            const [own, others] = await Promise.all([
                native.length ? dataClient.resolveResources([...native], signal) : [],
                external.length ? base.resolveResources(external, signal) : [],
            ]);
            const map = new Map([...own, ...others].map((item) => [resourceURI(item.ref), item]));
            return refs.map((ref) => map.get(resourceURI(ref))!);
        },
        available: (capability, operation, signal) =>
            capability.provider === "milo.data"
                ? Promise.resolve(
                      capability.id === "milo.resource.references" &&
                          nativeTypes.includes(capability.resourceType ?? "") &&
                          ["search", "open", "resolve", "preview"].includes(operation)
                  )
                : base.available(capability, operation, signal),
        call: async <T>(
            capability: Capability,
            operation: string,
            input: Record<string, unknown>,
            signal?: AbortSignal
        ) => {
            if (capability.provider !== "milo.data") return base.call<T>(capability, operation, input, signal);
            if (operation === "search" && typeof input.search === "string") {
                const pending = KnowledgeSearchTitles(input.search, 24);
                const result = JSON.parse(await (signal ? pending.cancelOn(signal) : pending));
                return result.items
                    .filter(
                        (item: { resource: { ref: { owner: string; type: string; id: string }; title: string } }) =>
                            item.resource.ref.owner === "milo.data" &&
                            item.resource.ref.type === capability.resourceType
                    )
                    .map((item: { resource: { ref: { id: string }; title: string } }) => ({
                        id: item.resource.ref.id,
                        name: item.resource.title,
                    })) as T;
            }
            if (operation !== "preview" || typeof input.id !== "string")
                throw Error("Unsupported Data resource operation");
            return (await dataClient.previewResource(
                { owner: "milo.data", type: capability.resourceType ?? "", id: input.id },
                signal
            )) as T;
        },
        open: async (capability, operation, input, signal) => {
            if (capability.provider !== "milo.data") return base.open(capability, operation, input, signal);
            if (operation !== "open" || typeof input.id !== "string") return false;
            const ref = { owner: "milo.data", type: capability.resourceType ?? "", id: input.id };
            const [descriptor] = await dataClient.resolveResources([ref], signal);
            if (descriptor?.status !== "available") return false;
            return actions.invoke(
                { id: openDataCollectionID, args: { collectionId: dataTarget(ref) } },
                "milo.data",
                { signal }
            );
        },
    } satisfies PluginIntegrations;
}

/** Native-only relation reader; intentionally not a plugin integration method. */
export async function knowledgeRelations(query: ResourceNeighborQuery, signal: AbortSignal) {
    if (!validResourceNeighborQuery(query)) throw Error("Invalid relation query");
    signal.throwIfAborted();
    const server = await nativePlugins.connect();
    signal.throwIfAborted();
    const reply = await server.ResourceRequest(resourceRelationsMethod, JSON.stringify(query)).cancelOn(signal);
    signal.throwIfAborted();
    if (reply.error) throw Error("Resource relations unavailable");
    const page = parseResourceNeighborPage(JSON.parse(reply.json), query);
    if (!page) throw Error("Invalid relation page");
    return page;
}

import type { RelationLoader } from "@milo-platform/view/resources";

/** Bridge the validated SDK reply to the presentation-only View contract. */
export const loadResourceRelations: RelationLoader = async ({ address, direction, after, snapshot, kind }, signal) => {
    const ref = parseResourceRef(address);
    if (!ref) throw Error("Invalid resource address");
    const page = await knowledgeRelations({ ref, direction, after, ...(kind ? { kind } : {}), ...(snapshot ? { snapshot } : {}) }, signal);
    return {
        items: page.items.map(({ relation, resource }) => ({
            key: resourceRelationKey(relation),
            address: resourceURI(resource.ref),
            title: resource.title,
            kind: relation.kind,
            sourceOwner: relation.source.owner,
            resourceType: resource.ref.owner + "/" + resource.ref.type,
        })),
        next: page.next,
        snapshot: page.snapshot,
        indexed: page.indexed,
        supported: page.supported,
        incomplete: page.incomplete,
    };
};
