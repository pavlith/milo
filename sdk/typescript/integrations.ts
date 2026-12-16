import { resourceURI, validResourceRef, type ResourceRef } from "./resource.ts";

export type Capability = { id: string; version: number };

export interface PluginIntegrations {
    available(capability: Capability, operation: string, signal?: AbortSignal): Promise<boolean>;
    call<T>(capability: Capability, operation: string, input: Record<string, unknown>, signal?: AbortSignal): Promise<T>;
    open(capability: Capability, operation: string, input: Record<string, unknown>, signal?: AbortSignal): Promise<boolean>;
}

export function pluginIntegrations(
    request: <T>(method: string, params: object, signal?: AbortSignal) => Promise<T>
): PluginIntegrations {
    return {
        available: ({ id, version }, operation, signal) =>
            request("integration.available", { id, version, operation }, signal),
        async call<T>({ id, version }: Capability, operation: string, input: Record<string, unknown>, signal?: AbortSignal) {
            return (await request<{ value: T }>("integration.call", { id, version, operation, input }, signal)).value;
        },
        async open({ id, version }, operation, input, signal) {
            return (await request<{ opened?: boolean }>("integration.call", { id, version, operation, input }, signal)).opened === true;
        },
    };
}

/** First-party peer reference directory. The host still checks every grant,
 * declared operation and provider activation; this is not the Knowledge API. */
export const referenceProviders = {
    task: { owner: "pavlith.task", type: "task", id: "tasks.references", version: 1 },
    contact: { owner: "pavlith.contact", type: "contact", id: "contacts.directory", version: 1 },
    message: { owner: "pavlith.mail", type: "message", id: "mail.references", version: 1 },
    entry: { owner: "pavlith.drive", type: "entry", id: "drive.references", version: 1 },
} as const;
export type ReferenceProvider = typeof referenceProviders[keyof typeof referenceProviders];
export type ResourceMatch = { ref: ResourceRef; uri: string; label: string };

export function referenceMatches(owner: string, type: string, items: unknown): ResourceMatch[] {
    if (!Array.isArray(items)) throw Error("Invalid reference results");
    const unique = new Map<string, ResourceMatch>();
    for (const item of items.slice(0, 24)) {
        if (!item || typeof item !== "object" || typeof item.name !== "string") continue;
        const ref = { owner, type, id: item.id };
        if (!validResourceRef(ref)) continue;
        const uri = resourceURI(ref);
        const label = item.name.replace(/\p{Cc}/gu, " ").trim().slice(0, 256).replace(/[\uD800-\uDBFF]$/, "").trim() || ref.id;
        unique.set(uri, { ref, uri, label });
    }
    return [...unique.values()];
}

export async function searchResourceReferences(api: PluginIntegrations | undefined, provider: ReferenceProvider,
    search: string, signal?: AbortSignal): Promise<ResourceMatch[]> {
    const term = search.trim();
    if (!term || new TextEncoder().encode(term).length > 192) throw Error("Invalid search");
    signal?.throwIfAborted();
    if (!api || !await api.available(provider, "search", signal)) throw Error("Provider unavailable");
    signal?.throwIfAborted();
    const items = await api.call<unknown>(provider, "search", { search: term }, signal);
    signal?.throwIfAborted();
    return referenceMatches(provider.owner, provider.type, items);
}

export async function openResourceReference(api: PluginIntegrations | undefined, ref: ResourceRef, signal?: AbortSignal): Promise<void> {
    if (!validResourceRef(ref)) throw Error("Invalid reference");
    const provider = Object.values(referenceProviders).find(item => item.owner === ref.owner && item.type === ref.type);
    signal?.throwIfAborted();
    if (!provider || !api || !await api.available(provider, "open", signal)) throw Error("Resource unavailable");
    signal?.throwIfAborted();
    if (!await api.open(provider, "open", { id: ref.id }, signal)) throw Error("Resource unavailable");
}
