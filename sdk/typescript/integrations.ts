import { parseResourceDescriptor, parseResourceRef, resourceURI, validResourceRef, type ResourceDescriptor, type ResourceRef } from "./resource.ts";

export type Capability = { id: string; version: number; provider?: string; resourceType?: string };

export interface PluginIntegrations {
    discoverReferences(signal?: AbortSignal): Promise<ReferenceProviderInfo[]>;
    resolveResources(refs: readonly ResourceRef[], signal?: AbortSignal): Promise<ResourceDescriptor[]>;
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
            const providers = new Map<string, ReferenceProviderInfo>();
            for (const item of result) {
                if (!item || typeof item !== "object") continue;
                const provider = parseReferenceProviderInfo(item);
                if (!provider) continue;
                providers.set(referenceProviderKey(provider), provider);
            }
            return [...providers.values()];
        },
        async resolveResources(refs, signal) {
            signal?.throwIfAborted();
            if (!refs.length || refs.length > maxResourceResolveBatch || !refs.every(validResourceRef)) throw Error("Invalid resource batch");
            const requested = refs.map(({ owner, type, id }) => ({ owner, type, id }));
            const raw = await request<unknown>("integration.resolve", { refs: requested }, signal);
            signal?.throwIfAborted();
            if (!Array.isArray(raw) || raw.length !== requested.length) throw Error("Invalid resource descriptors");
            return requested.map((ref, index) => {
                const descriptor = parseResourceDescriptor(raw[index], ref);
                if (!descriptor) throw Error("Invalid resource descriptor");
                return descriptor;
            });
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
export type ReferenceProviderInfo = ReferenceProvider & {
    operations: readonly ("search" | "open" | "resolve" | "preview" | "media-read" | "file-search" | "file-import")[];
    presentation?: { title: { en: string; ru: string }; icon?: string };
};

const resourceIcons = new Set(["box", "file", "search", "terminal", "mail", "users", "folder", "tasks", "contact", "building", "table"]);
function presentationTitle(value: unknown): value is string {
    return typeof value === "string" && !!value.trim() && !/[\p{Cc}\p{Cs}]/u.test(value) && new TextEncoder().encode(value).length <= 160;
}
export function parseReferenceProviderInfo(value: unknown): ReferenceProviderInfo | undefined {
    if (!value || typeof value !== "object" || Array.isArray(value)) return;
    const item = value as Record<string, unknown>;
    const ref = { owner: item.owner, type: item.type, id: "x" };
    if (!validResourceRef(ref) || !Array.isArray(item.operations) ||
        !item.operations.includes("search") || !item.operations.includes("open") ||
        item.operations.some(op => op !== "search" && op !== "open" && op !== "resolve" && op !== "preview" && op !== "media-read" && op !== "file-search" && op !== "file-import") ||
        ((item.operations.includes("preview") || item.operations.includes("media-read") || item.operations.includes("file-search") || item.operations.includes("file-import")) && !item.operations.includes("resolve")) || (item.operations.includes("file-import") && !item.operations.includes("file-search")) || new Set(item.operations).size !== item.operations.length) return;
    const provider: ReferenceProviderInfo = { owner: ref.owner, type: ref.type, operations: [...item.operations] };
    const presentation = item.presentation;
    if (presentation && typeof presentation === "object" && "title" in presentation) {
        const title = presentation.title;
        if (title && typeof title === "object" && "en" in title && "ru" in title &&
            presentationTitle(title.en) && presentationTitle(title.ru)) {
            const icon = "icon" in presentation && typeof presentation.icon === "string" && resourceIcons.has(presentation.icon) ? presentation.icon : undefined;
            provider.presentation = { title: { en: title.en, ru: title.ru }, ...(icon ? { icon } : {}) };
        }
    }
    return provider;
}
export type ReferenceProviderKey = `${string}/${string}`;

export function referenceProviderKey(provider: ReferenceProvider): ReferenceProviderKey {
    return `${provider.owner}/${provider.type}`;
}

export function parseReferenceProvider(key: string): ReferenceProvider | undefined {
    const ref = parseResourceRef("milo://" + key + "/x");
    return ref && { owner: ref.owner, type: ref.type };
}

export async function discoverResourceReferences(api: PluginIntegrations | undefined, signal?: AbortSignal): Promise<ReferenceProviderInfo[]> {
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

export async function openResourceReference(api: PluginIntegrations | undefined, ref: ResourceRef, signal?: AbortSignal, context?: ResourceRef): Promise<void> {
    if (!validResourceRef(ref) || (context !== undefined && (!validResourceRef(context) || context.owner !== ref.owner)))
        throw Error("Invalid reference");
    const capability = referenceCapability(ref);
    signal?.throwIfAborted();
    if (!api || !await api.available(capability, "open", signal)) throw Error("Resource unavailable");
    signal?.throwIfAborted();
    if (!await api.open(capability, "open", { id: ref.id, ...(context && { context }) }, signal)) throw Error("Resource unavailable");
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


export type LiveResourcePresentation = { status: ResourceDescriptor["status"]; title?: string; icon?: string; typeTitle?: { en: string; ru: string }; revision?: string };
export type LiveResourceSubscription = (uri: string, receive: (value: LiveResourcePresentation) => void) => () => void;

/** Ephemeral metadata, scoped to a caller transport, never persisted. */
export function liveResourceLinks(api: PluginIntegrations | undefined, interval = 15000): LiveResourceSubscription {
    type Entry = { ref: ResourceRef; listeners: Set<(value: LiveResourcePresentation) => void>; value?: LiveResourcePresentation };
    const entries = new Map<string, Entry>();
    let timer: ReturnType<typeof setTimeout> | undefined;
    let active: AbortController | undefined;
    let pending = false;
    function schedule(delay: number) {
        if (timer !== undefined) clearTimeout(timer);
        timer = undefined;
        if (entries.size && !active) timer = setTimeout(() => { timer = undefined; void refresh(); }, delay);
    }
    function wake() { if (active) pending = true; else schedule(0); }
    async function refresh() {
        if (!entries.size || active) return;
        const request = new AbortController();
        active = request; pending = false;
        const snapshot = [...entries.entries()];
        function publish(key: string, entry: Entry, value: LiveResourcePresentation) {
            if (request.signal.aborted || entries.get(key) !== entry) return;
            entry.value = value;
            for (const listener of [...entry.listeners]) if (entry.listeners.has(listener)) listener(value);
        }
        try {
            const providers = await discoverResourceReferences(api, request.signal).catch(() => []);
            request.signal.throwIfAborted();
            const presentations = new Map(providers.map(p => [referenceProviderKey(p), p.presentation]));
            for (let i = 0; i < snapshot.length; i += maxResourceResolveBatch) {
                request.signal.throwIfAborted();
                const batch = snapshot.slice(i, i + maxResourceResolveBatch).filter(([key, entry]) => entries.get(key) === entry);
                if (!batch.length) continue;
                try {
                    const values = await resolveResources(api, batch.map(([, entry]) => entry.ref), request.signal);
                    batch.forEach(([key, entry], index) => {
                        const item = values[index];
                        publish(key, entry, item.status === "available"
                            ? { status: item.status, title: item.resource.title, icon: presentations.get(referenceProviderKey(entry.ref))?.icon,
                                typeTitle: presentations.get(referenceProviderKey(entry.ref))?.title, revision: item.resource.revision }
                            : { status: item.status });
                    });
                } catch {
                    for (const [key, entry] of batch) publish(key, entry, { status: "unavailable" });
                }
            }
        } catch { /* Aborted refresh. */ }
        finally {
            if (active === request) { active = undefined; schedule(pending ? 0 : interval); }
        }
    }
    return (uri, receive) => {
        const ref = parseResourceRef(uri);
        if (!ref) { receive({ status: "unavailable" }); return () => {}; }
        const first = entries.size === 0;
        let entry = entries.get(uri);
        const fresh = !entry;
        if (!entry) { entry = { ref, listeners: new Set() }; entries.set(uri, entry); }
        const listener = (value: LiveResourcePresentation) => receive(value);
        entry.listeners.add(listener);
        if (entry.value) listener(entry.value);
        if (first && typeof window !== "undefined") window.addEventListener("focus", wake);
        if (fresh) wake();
        const subscribed = entry;
        return () => {
            subscribed.listeners.delete(listener);
            if (!subscribed.listeners.size && entries.get(uri) === subscribed) entries.delete(uri);
            if (!entries.size) {
                if (timer !== undefined) clearTimeout(timer);
                timer = undefined; active?.abort(); active = undefined; pending = false;
                if (typeof window !== "undefined") window.removeEventListener("focus", wake);
            }
        };
    };
}


export type ResourcePreviewField = { label: { en: string; ru: string }; value: string };
export type ResourcePreview = { ref: ResourceRef; fields: ResourcePreviewField[] };
function previewText(value: unknown, limit: number): value is string {
    return typeof value === "string" && !!value.trim() && !/[\p{Cs}]/u.test(value) &&
        !/\p{Cc}/u.test(value.replace(/[\n\t]/g, "")) && new TextEncoder().encode(value).length <= limit;
}
function previewObject(value: unknown): value is Record<string, unknown> {
    return !!value && typeof value === "object" && !Array.isArray(value);
}
function exactKeys(value: Record<string, unknown>, keys: string[]) {
    return Object.keys(value).length === keys.length && keys.every(key => Object.hasOwn(value, key));
}
export function parseResourcePreview(value: unknown, ref: ResourceRef): ResourcePreview | undefined {
    if (!previewObject(value) || !exactKeys(value, ["ref", "fields"]) ||
        !previewObject(value.ref) || !exactKeys(value.ref, ["owner", "type", "id"]) ||
        !validResourceRef(value.ref) || resourceURI(value.ref) !== resourceURI(ref) ||
        !Array.isArray(value.fields) || value.fields.length > 8) return;
    const fields: ResourcePreviewField[] = [];
    for (const field of value.fields) {
        if (!previewObject(field) || !exactKeys(field, ["label", "value"]) ||
            !previewObject(field.label) || !exactKeys(field.label, ["en", "ru"]) ||
            !previewText(field.label.en, 80) || !previewText(field.label.ru, 80) || !previewText(field.value, 512)) return;
        fields.push({ label: { en: field.label.en, ru: field.label.ru }, value: field.value });
    }
    return { ref: { ...ref }, fields };
}

/** Lazy, read-only extension. Providers without preview retain the generic card. */
export async function previewResource(api: PluginIntegrations | undefined, uri: string, signal?: AbortSignal): Promise<ResourcePreviewField[]> {
    const ref = parseResourceRef(uri);
    if (!ref) throw Error("Invalid resource reference");
    signal?.throwIfAborted();
    if (!api) throw Error("Resource preview unavailable");
    const capability = referenceCapability(ref);
    if (!await api.available(capability, "preview", signal)) return [];
    signal?.throwIfAborted();
    const raw = await api.call<unknown>(capability, "preview", { id: ref.id }, signal);
    signal?.throwIfAborted();
    if (raw === null) return [];
    const preview = parseResourcePreview(raw, ref);
    if (!preview) throw Error("Invalid resource preview");
    return preview.fields;
}

export const maxResourceMediaBytes = 1024 * 1024;
const maxMediaChunkBytes = 40 * 1024;
const mediaTypes = new Set(["image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp"]);
export type ResourceMedia = { mime: string; revision: string; bytes: Uint8Array };

function parseMediaBlock(value: unknown, ref: ResourceRef, offset: number, revision: string) {
    if (!value || typeof value !== "object" || Array.isArray(value)) throw Error("Invalid media block");
    const block = value as Record<string, unknown>;
    if (Object.keys(block).some(key => !["ref", "revision", "mime", "size", "data", "next"].includes(key)) ||
        !validResourceRef(block.ref) || resourceURI(block.ref) !== resourceURI(ref) ||
        typeof block.revision !== "string" || !block.revision.trim() ||
        new TextEncoder().encode(block.revision).length > 128 || /[\p{Cc}\p{Cs}]/u.test(block.revision) ||
        (revision && revision !== block.revision) ||
        typeof block.mime !== "string" || !mediaTypes.has(block.mime) ||
        typeof block.size !== "number" || !Number.isSafeInteger(block.size) || block.size <= 0 || block.size > maxResourceMediaBytes ||
        typeof block.next !== "number" || !Number.isSafeInteger(block.next) || block.next <= offset || block.next > block.size ||
        typeof block.data !== "string" || block.data.length > Math.ceil(maxMediaChunkBytes / 3) * 4) throw Error("Invalid media block");
    const decoded = atob(block.data);
    if (btoa(decoded) !== block.data || decoded.length !== block.next - offset || decoded.length > maxMediaChunkBytes) throw Error("Invalid media bytes");
    return { mime: block.mime, revision: block.revision, size: block.size, next: block.next, decoded };
}

/** Read one bounded, revision-pinned raster image via the owner, not a file URL. */
export async function readResourceMedia(api: PluginIntegrations | undefined, uri: string, signal?: AbortSignal): Promise<ResourceMedia | undefined> {
    const ref = parseResourceRef(uri);
    if (!ref) throw Error("Invalid resource reference");
    signal?.throwIfAborted();
    if (!api) throw Error("Resource media unavailable");
    const capability = referenceCapability(ref);
    if (!await api.available(capability, "media-read", signal)) return undefined;
    signal?.throwIfAborted();
    let offset = 0, revision = "", mime = "";
    let bytes: Uint8Array | undefined;
    for (let count = 0; count < 256; count++) {
        signal?.throwIfAborted();
        const raw = await api.call<unknown>(capability, "media-read", { id: ref.id, revision, offset }, signal);
        signal?.throwIfAborted();
        const block = parseMediaBlock(raw, ref, offset, revision);
        if (!bytes) {
            bytes = new Uint8Array(block.size);
            revision = block.revision;
            mime = block.mime;
        } else if (bytes.length !== block.size || mime !== block.mime) throw Error("Media changed during read");
        for (let i = 0; i < block.decoded.length; i++) bytes[offset + i] = block.decoded.charCodeAt(i);
        offset = block.next;
        if (offset === bytes.length) return { mime, revision, bytes };
    }
    throw Error("Too many media blocks");
}

export type ResourceFileFilter = "file" | "image";

/** Search a provider's files with a server-side filter before pagination. */
export async function searchResourceFiles(api: PluginIntegrations | undefined, provider: ReferenceProvider,
    kind: ResourceFileFilter, search: string, after = "", signal?: AbortSignal): Promise<{ items: ResourceMatch[]; next: string }> {
    const term = search.trim();
    if ((kind !== "file" && kind !== "image") || !term || new TextEncoder().encode(term).length > 192 ||
        typeof after !== "string" || after.length > 1024 || !/^[A-Za-z0-9_=-]*$/.test(after)) throw Error("Invalid file search");
    signal?.throwIfAborted();
    const capability = referenceCapability(provider);
    if (!api || !await api.available(capability, "file-search", signal)) throw Error("File provider unavailable");
    signal?.throwIfAborted();
    const value = await api.call<unknown>(capability, "file-search", { kind, search: term, after }, signal);
    signal?.throwIfAborted();
    if (!value || typeof value !== "object" || Array.isArray(value)) throw Error("Invalid file search page");
    const page = value as Record<string, unknown>;
    if (!Array.isArray(page.items) || page.items.length > 24 || typeof page.next !== "string" ||
        page.next.length > 1024 || !/^[A-Za-z0-9_=-]*$/.test(page.next) || (!!page.next && page.next === after)) throw Error("Invalid file search page");
    return { items: referenceMatches(provider.owner, provider.type, page.items), next: page.next };
}

export const maxResourceImportBytes = 1024 * 1024;
const importChunkBytes = 4096;

/** Import a new resource, never replace an existing one. The caller must
 * explicitly choose the file and provider. No native file path is accepted. */
export async function importResourceFile(api: PluginIntegrations | undefined, provider: ReferenceProvider,
    kind: ResourceFileFilter, file: Pick<File, "name" | "type" | "size" | "slice">, signal?: AbortSignal,
    progress?: (received: number) => void): Promise<ResourceMatch> {
    const name = file.name.trim(), mime = file.type || "application/octet-stream";
    if ((kind !== "image" && kind !== "file") || !name || name === "." || name === ".." ||
        /[\\/:\p{Cc}\p{Cs}]/u.test(name) || new TextEncoder().encode(name).length > 240 ||
        !Number.isSafeInteger(file.size) || file.size < 0 || file.size > maxResourceImportBytes ||
        mime.length > 160 || /[\p{Cc}\p{Cs}]/u.test(mime) ||
        (kind === "image" && (!mediaTypes.has(mime) || file.size === 0))) throw Error("Invalid import file");
    signal?.throwIfAborted();
    const capability = referenceCapability(provider);
    if (!api || !await api.available(capability, "file-import", signal)) throw Error("Import provider unavailable");
    signal?.throwIfAborted();
    const token = Array.from(crypto.getRandomValues(new Uint8Array(16)), b => b.toString(16).padStart(2, "0")).join("");
    let committed = false;
    try {
        await api.call(capability, "file-import", { phase: "begin", token, kind, name, mime, size: file.size }, signal);
        for (let offset = 0; offset < file.size; offset += importChunkBytes) {
            signal?.throwIfAborted();
            const bytes = new Uint8Array(await file.slice(offset, offset + importChunkBytes).arrayBuffer());
            signal?.throwIfAborted();
            if (bytes.length !== Math.min(importChunkBytes, file.size - offset)) throw Error("File changed");
            const data = btoa(String.fromCharCode(...bytes));
            await api.call(capability, "file-import", { phase: "write", token, offset, data }, signal);
            progress?.(offset + bytes.length);
        }
        signal?.throwIfAborted();
        const value = await api.call<unknown>(capability, "file-import", { phase: "finish", token }, signal);
        committed = true;
        signal?.throwIfAborted();
        if (!value || typeof value !== "object" || Array.isArray(value)) throw Error("Invalid import receipt");
        const receipt = value as Record<string, unknown>;
        if (!validResourceRef(receipt.ref) || receipt.ref.owner !== provider.owner || receipt.ref.type !== provider.type ||
            typeof receipt.name !== "string" || receipt.name !== name) throw Error("Invalid import receipt");
        const match = referenceMatches(provider.owner, provider.type, [{ id: receipt.ref.id, name: receipt.name }])[0];
        if (!match) throw Error("Invalid imported resource");
        return match;
    } finally {
        if (!committed) {
            // Independent, bounded cleanup even if the UI cancelled the upload.
            try { await api.call(capability, "file-import", { phase: "cancel", token }, AbortSignal.timeout(2000)); }
            catch { /* Provider expires abandoned staging rows. */ }
        }
    }
}
