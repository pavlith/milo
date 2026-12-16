import { parseResourceRef, resourceURI, validResourceRef, type ResourceRef } from "./resource.ts";

export type Capability = { id: string; version: number; provider?: string; resourceType?: string };

export interface PluginIntegrations {
    discoverReferences(signal?: AbortSignal): Promise<ReferenceProvider[]>;
    available(capability: Capability, operation: string, signal?: AbortSignal): Promise<boolean>;
    call<T>(capability: Capability, operation: string, input: Record<string, unknown>, signal?: AbortSignal): Promise<T>;
    open(capability: Capability, operation: string, input: Record<string, unknown>, signal?: AbortSignal): Promise<boolean>;
}

export function pluginIntegrations(
    request: <T>(method: string, params: object, signal?: AbortSignal) => Promise<T>
): PluginIntegrations {
    const selector = ({ id, version, provider, resourceType }: Capability) => ({
        id, version,
        ...(provider !== undefined ? { provider } : {}),
        ...(resourceType !== undefined ? { resourceType } : {}),
    });
    return {
        async discoverReferences(signal) {
            signal?.throwIfAborted();
            const result = await request<unknown>("integration.discover", { id: "milo.resource.references", version: 1 }, signal);
            signal?.throwIfAborted();
            if (!Array.isArray(result)) throw Error("Invalid reference providers");
            const providers = new Map<string, ReferenceProvider>();
            for (const item of result) {
                if (!item || typeof item !== "object") continue;
                const { owner, type } = item;
                if (!validResourceRef({ owner, type, id: "x" })) continue;
                const provider = { owner, type };
                providers.set(referenceProviderKey(provider), provider);
            }
            return [...providers.values()];
        },
        available: (capability, operation, signal) =>
            request("integration.available", { ...selector(capability), operation }, signal),
        async call<T>(capability: Capability, operation: string, input: Record<string, unknown>, signal?: AbortSignal) {
            return (await request<{ value: T }>("integration.call", { ...selector(capability), operation, input }, signal)).value;
        },
        async open(capability, operation, input, signal) {
            return (await request<{ opened?: boolean }>("integration.call", { ...selector(capability), operation, input }, signal)).opened === true;
        },
    };
}

/** Peer reference providers are selected by resource identity, never by a domain capability name. */
export type ReferenceProvider = Pick<ResourceRef, "owner" | "type">;
export type ReferenceProviderKey = `${string}/${string}`;

export function referenceProviderKey(provider: ReferenceProvider): ReferenceProviderKey {
    return `${provider.owner}/${provider.type}`;
}

export function parseReferenceProvider(key: string): ReferenceProvider | undefined {
    const ref = parseResourceRef("milo://" + key + "/x");
    return ref && { owner: ref.owner, type: ref.type };
}

export async function discoverResourceReferences(api: PluginIntegrations | undefined, signal?: AbortSignal): Promise<ReferenceProvider[]> {
    if (!api) throw Error("Provider discovery unavailable");
    return api.discoverReferences(signal);
}

function referenceCapability(provider: ReferenceProvider): Capability {
    if (!validResourceRef({ ...provider, id: "x" })) throw Error("Invalid reference provider");
    return { id: "milo.resource.references", version: 1, provider: provider.owner, resourceType: provider.type };
}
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
    const capability = referenceCapability(provider);
    if (!api || !await api.available(capability, "search", signal)) throw Error("Provider unavailable");
    signal?.throwIfAborted();
    const items = await api.call<unknown>(capability, "search", { search: term }, signal);
    signal?.throwIfAborted();
    return referenceMatches(provider.owner, provider.type, items);
}

export async function openResourceReference(api: PluginIntegrations | undefined, ref: ResourceRef, signal?: AbortSignal): Promise<void> {
    if (!validResourceRef(ref)) throw Error("Invalid reference");
    const capability = referenceCapability(ref);
    signal?.throwIfAborted();
    if (!api || !await api.available(capability, "open", signal)) throw Error("Resource unavailable");
    signal?.throwIfAborted();
    if (!await api.open(capability, "open", { id: ref.id }, signal)) throw Error("Resource unavailable");
}

const maxResourceResolveBatch = 8;
export const maxResourceResolveSelection = 64;

/** Resolve explicit identities in bounded sequential batches; preserve input order. */
export async function resolveResources(api: PluginIntegrations | undefined, refs: readonly ResourceRef[], signal?: AbortSignal): Promise<ResourceDescriptor[]> {
    signal?.throwIfAborted();
    if (refs.length > maxResourceResolveSelection || !refs.every(validResourceRef)) throw Error("Invalid resource selection");
    if (!refs.length) return [];
    if (!api) throw Error("Resource resolution unavailable");
    const keys = refs.map(resourceURI);
    const unique = new Map(keys.map((key, index) => [key, refs[index]]));
    const requested = [...unique.values()];
    const resolved = new Map<string, ResourceDescriptor>();
    for (let i = 0; i < requested.length; i += maxResourceResolveBatch) {
        signal?.throwIfAborted();
        const batch = requested.slice(i, i + maxResourceResolveBatch);
        const descriptors = await api.resolveResources(batch, signal);
        signal?.throwIfAborted();
        if (descriptors.length !== batch.length) throw Error("Invalid resource descriptors");
        for (let j = 0; j < batch.length; j++) {
            const descriptor = parseResourceDescriptor(descriptors[j], batch[j]);
            if (!descriptor) throw Error("Invalid resource descriptor");
            resolved.set(resourceURI(batch[j]), descriptor);
        }
    }
    return keys.map(key => resolved.get(key)!);
}

export async function resolveResource(api: PluginIntegrations | undefined, ref: ResourceRef, signal?: AbortSignal): Promise<ResourceDescriptor> {
    return (await resolveResources(api, [ref], signal))[0];
}
