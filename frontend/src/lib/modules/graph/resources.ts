import { parseResourceRef, resourceURI, resourceRelationKey, resourceRelationsMethod, validResourceNeighborQuery, parseResourceNeighborPage, type ResourceNeighborQuery } from "@milo-platform/plugin-ui/resource";
import { pluginIntegrations } from "@milo-platform/plugin-ui/integrations";
import type { ActionRegistry } from "@milo-platform/workbench/actions/registry";
import { nativePlugins } from "$lib/platform/plugins";
import { resolveIntegration } from "../plugins/integrations";

export function knowledgeResources(actions: ActionRegistry) {
    return pluginIntegrations(async <T>(method: string, params: object, signal?: AbortSignal): Promise<T> => {
        const lifetime = signal ?? new AbortController().signal;
        lifetime.throwIfAborted();
        const server = await nativePlugins.connect();
        lifetime.throwIfAborted();
        const reply = await server.ResourceRequest(method, JSON.stringify(params)).cancelOn(lifetime);
        lifetime.throwIfAborted();
        if (reply.error) throw Error("Resource request failed");
        const value: unknown = JSON.parse(reply.json);
        if (method === "integration.call") {
            return await resolveIntegration(server, value, lifetime, (ref, owner) =>
                actions.invoke(ref, owner, { signal: lifetime })) as T;
        }
        return value as T;
    });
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
export const loadResourceRelations: RelationLoader = async ({ address, direction, after, snapshot }, signal) => {
    const ref = parseResourceRef(address);
    if (!ref) throw Error("Invalid resource address");
    const page = await knowledgeRelations({ ref, direction, after, ...(snapshot ? { snapshot } : {}) }, signal);
    return {
        items: page.items.map(({ relation, resource }) => ({
            key: resourceRelationKey(relation), address: resourceURI(resource.ref), title: resource.title,
            kind: relation.kind, sourceOwner: relation.source.owner, resourceType: resource.ref.owner + "/" + resource.ref.type,
        })),
        next: page.next, snapshot: page.snapshot, indexed: page.indexed, supported: page.supported, incomplete: page.incomplete,
    };
};
