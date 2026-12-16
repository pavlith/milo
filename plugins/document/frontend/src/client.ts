import { ownedClient, resourceID, validResourceID, type OwnedTransport } from "@milo-platform/plugin-ui/workspace";
import { parseDocument, serializeDocument, maxDocumentBytes, type RichDocument } from "@milo-platform/editor/document";
import { checksum } from "./checksum";
import { parseResourceRef, resourceURI } from "@milo-platform/plugin-ui/resource";

export const owner = "pavlith.document";
export type Ref = { id: string; revision: number };
export type Summary = Ref & { title: string; created: number; updated: number };
export type Document = Summary & { content: RichDocument };
type Header = Summary & { size: number };
type Chunk = Ref & { offset: number; size: number; data: string };
export type Page = { items: Summary[]; next: string };
const readBytes = 32768, writeBytes = 4096;

export const referenceProviders = {
    task: { owner: "pavlith.task", type: "task", id: "tasks.references", version: 1 },
    contact: { owner: "pavlith.contact", type: "contact", id: "contacts.directory", version: 1 },
    message: { owner: "pavlith.mail", type: "message", id: "mail.references", version: 1 },
    entry: { owner: "pavlith.drive", type: "entry", id: "drive.references", version: 1 },
} as const;
export type ReferenceKind = "document" | "block" | keyof typeof referenceProviders;
export type ReferenceMatch = { uri: string; label: string };
export function referenceMatch(owner: string, type: string, id: string, name: string): ReferenceMatch | undefined {
    const uri = resourceURI({ owner, type, id });
    if (!uri || typeof name !== "string") return;
    const label = name.replace(/\p{Cc}/gu, " ").trim().slice(0, 256).replace(/[\uD800-\uDBFF]$/, "").trim() || id.slice(0, 256);
    return { uri, label };
}

export function documentResource(value: string) {
    const fresh = value.startsWith("new:");
    const id = fresh ? value.slice(4) : value;
    return validResourceID(id) && id.length === 32 ? { id, fresh } : undefined;
}

function encode(bytes: Uint8Array) {
    let binary = "";
    for (const byte of bytes) binary += String.fromCharCode(byte);
    return btoa(binary);
}

function decode(value: string, expected: number) {
    if (typeof value !== "string" || value.length !== Math.ceil(expected / 3) * 4) throw new Error("Invalid chunk");
    const binary = atob(value);
    if (binary.length !== expected || btoa(binary) !== value) throw new Error("Invalid chunk");
    return Uint8Array.from(binary, c => c.charCodeAt(0));
}

export function documentClient(transport: OwnedTransport) {
    const { query, mutate, open } = ownedClient(owner, transport);
    return {
        list: (search = "", after = "", signal?: AbortSignal) => query<Page>("list", { search, after }, signal),
        open: (id: string) => open("open", id),
        async openBlock(documentId: string, blockId: string) {
            if (!validResourceID(documentId) || !validResourceID(blockId)) throw Error("Invalid block");
            if (!await transport.invoke({ id: owner + ".open", args: { resource: documentId, anchor: blockId } })) throw Error("Block unavailable");
        },
        create: () => open("open", "new:" + resourceID()),
        locateBlock: (id: string, signal?: AbortSignal) =>
            query<{ id: string; documentId: string; revision: number } | null>("block-location", { id }, signal),
        async findReferences(kind: ReferenceKind, search: string, signal?: AbortSignal): Promise<ReferenceMatch[]> {
            const term = search.trim();
            if (!term || new TextEncoder().encode(term).length > 192) throw Error("Invalid search");
            let items: { id: string; name: string }[], targetOwner: string, type: string;
            if (kind === "block") {
                const ref = parseResourceRef(term);
                const id = ref?.owner === owner && ref.type === "block" ? ref.id : term;
                if (!validResourceID(id)) return [];
                const item = await query<{ id: string; title: string } | null>("block-location", { id }, signal);
                items = item && item.id === id ? [{ id, name: item.title }] : [];
                targetOwner = owner;
                type = "block";
            } else if (kind === "document") {
                const page = await query<Page>("list", { search: term, after: "" }, signal);
                items = page.items.map(item => ({ id: item.id, name: item.title }));
                targetOwner = owner;
                type = "document";
            } else {
                const cap = referenceProviders[kind], api = transport.integrations;
                if (!cap || !api || !await api.available(cap, "search", signal)) throw Error("Provider unavailable");
                items = await api.call<typeof items>(cap, "search", { search: term }, signal);
                targetOwner = cap.owner;
                type = cap.type;
            }
            const unique = new Map<string, ReferenceMatch>();
            for (const item of items.slice(0, 24)) {
                const match = referenceMatch(targetOwner, type, item.id, item.name);
                if (match) unique.set(match.uri, match);
            }
            return [...unique.values()];
        },
        async openReference(uri: string, signal?: AbortSignal) {
            const ref = parseResourceRef(uri);
            if (!ref) throw Error("Invalid reference");
            if (ref.owner === owner && ref.type === "document" && validResourceID(ref.id)) {
                const item = await query<Header | null>("read-header", { id: ref.id }, signal);
                if (!item || item.id !== ref.id) throw Error("Document unavailable");
                signal?.throwIfAborted();
                await open("open", ref.id);
                return;
            }
            const cap = Object.values(referenceProviders).find(item => item.owner === ref.owner && item.type === ref.type);
            const api = transport.integrations;
            if (!cap || !api || !await api.available(cap, "open", signal) ||
                !await api.open(cap, "open", { id: ref.id }, signal)) throw Error("Resource unavailable");
        },
        async read(id: string, signal?: AbortSignal): Promise<Document | null> {
            const header = await query<Header | null>("read-header", { id }, signal);
            if (!header) return null;
            if (header.id !== id || !Number.isSafeInteger(header.revision) || header.revision < 1 ||
                !Number.isSafeInteger(header.size) || header.size < 1 || header.size > maxDocumentBytes) throw new Error("Invalid header");
            const bytes = new Uint8Array(header.size);
            for (let offset = 0; offset < header.size; offset += readBytes) {
                signal?.throwIfAborted();
                const part = await query<Chunk>("read-chunk", { id, revision: header.revision, offset }, signal);
                if (part.id !== id || part.revision !== header.revision || part.offset !== offset || part.size !== header.size) throw new Error("Document changed");
                bytes.set(decode(part.data, Math.min(readBytes, header.size - offset)), offset);
            }
            signal?.throwIfAborted();
            return { id, revision: header.revision, title: header.title, created: header.created, updated: header.updated,
                content: parseDocument(new TextDecoder("utf-8", { fatal: true }).decode(bytes)) };
        },
        async save(ref: Ref, title: string, content: RichDocument, signal?: AbortSignal): Promise<void> {
            const bytes = new TextEncoder().encode(serializeDocument(content));
            const sha256 = await checksum(bytes);
            const transfer = resourceID();
            signal?.throwIfAborted();
            try {
                await mutate("write-begin", { transfer, ...ref, title, size: bytes.length, sha256 });
                for (let offset = 0; offset < bytes.length; offset += writeBytes) {
                    signal?.throwIfAborted();
                    await mutate("write-chunk", { transfer, offset, data: encode(bytes.subarray(offset, offset + writeBytes)) });
                }
                signal?.throwIfAborted();
                await mutate("write-commit", { transfer });
            } catch (error) {
                // Commit may already have succeeded if its response was lost.
                // The caller must reload/compare before any retry.
                await mutate("write-cancel", { transfer }).catch(() => {});
                throw error;
            }
        },
        remove: ({ id, revision }: Ref) => mutate("delete", { id, revision }),
    };
}
export type DocumentClient = ReturnType<typeof documentClient>;
