import { ownedClient, resourceID, validResourceID, type OwnedTransport } from "@milo-platform/plugin-ui/workspace";
import { parseDocument, serializeDocument, maxDocumentBytes, type RichDocument } from "@milo-platform/editor/document";

export const owner = "pavlith.document";
export type Ref = { id: string; revision: number };
export type Summary = Ref & { title: string; created: number; updated: number };
export type Document = Summary & { content: RichDocument };
type Header = Summary & { size: number };
type Chunk = Ref & { offset: number; size: number; data: string };
export type Page = { items: Summary[]; next: string };
const readBytes = 32768, writeBytes = 4096;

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
        create: () => open("open", "new:" + resourceID()),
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
            // Opaque sandbox frames need a secure context for SubtleCrypto.
            // Never omit the checksum or fall back to an unchecked write.
            if (!crypto.subtle) throw new Error("SHA-256 unavailable");
            const sha256 = Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256", bytes)), b => b.toString(16).padStart(2, "0")).join("");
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
