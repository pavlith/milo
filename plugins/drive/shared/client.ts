import { ownedClient, resourceID, type OwnedTransport } from "@milo-platform/plugin-ui/workspace";

export const owner = "pavlith.drive";
export const maxBytes = 16 * 1024 * 1024;
const chunkBytes = 4096;

export type Ref = { id: string; revision: number };
export type Entry = Ref & {
    parent: string; kind: "file" | "folder"; name: string; version: number; size: number;
    mime: string; updated: number; trashed: boolean; created?: number; path?: string; publicURL?: string;
};
export type PathItem = { id: string; name: string };
export type Version = { version: number; size: number; mime: string; created: number };
export type Directory = { items: Entry[]; path: PathItem[]; next: string };

export function driveClient(transport: OwnedTransport, exportDrive?: (id: string, version: number, signal: AbortSignal) => Promise<boolean>) {
    const { query, mutate, open } = ownedClient(owner, transport);
    const ref = ({ id, revision }: Ref) => ({ id, revision });
    return {
        list: (input: { parent: string; search: string; trash: boolean; global?: boolean }, after = "", signal?: AbortSignal) =>
            query<Directory>("list", { ...input, after }, signal),
        entry: (id: string, signal?: AbortSignal) => query<Entry>("entry", { id }, signal),
        versions: (id: string, before = 0, signal?: AbortSignal) =>
            query<{ items: Version[]; next: number }>("versions", { id, before }, signal),
        read: async (id: string, version: number, size: number, signal: AbortSignal) => {
            if (!Number.isSafeInteger(size) || size < 0 || size > maxBytes) throw new RangeError("Invalid Drive file size");
            const bytes = new Uint8Array(size);
            for (let offset = 0; offset < size;) {
                signal.throwIfAborted();
                const block = await query<{ data: string; next: number }>("read", { id, version, offset }, signal);
                signal.throwIfAborted();
                const decoded = atob(block.data);
                if (!decoded.length || block.next !== offset + decoded.length || block.next > size) throw new Error("Invalid Drive file block");
                for (let i = 0; i < decoded.length; i++) bytes[offset + i] = decoded.charCodeAt(i);
                offset = block.next;
            }
            return bytes;
        },
        upload: async (file: File, parent: string, target: Entry | undefined, signal: AbortSignal, progress: (fraction: number) => void) => {
            if (file.size > maxBytes) throw new RangeError("Drive file exceeds 16 MiB");
            const id = resourceID();
            signal.throwIfAborted();
            try {
                await mutate("upload-begin", { id, entry: target?.id ?? resourceID(), parent, name: target?.name ?? file.name,
                    mime: file.type || "application/octet-stream", size: file.size, revision: target?.revision ?? 0 });
                for (let offset = 0; offset < file.size; offset += chunkBytes) {
                    signal.throwIfAborted();
                    const bytes = new Uint8Array(await file.slice(offset, offset + chunkBytes).arrayBuffer());
                    signal.throwIfAborted();
                    await mutate("upload-write", { id, offset, data: btoa(String.fromCharCode(...bytes)) });
                    progress((offset + bytes.length) / file.size);
                }
                signal.throwIfAborted();
                await mutate("upload-finish", { id });
            } catch (error) {
                await mutate("upload-cancel", { id }).catch(() => {});
                throw error;
            }
        },
        folder: (parent: string, name: string) => mutate("folder", { id: resourceID(), revision: 0, parent, name }),
        move: (entry: Ref, parent: string, name: string) => mutate("move", { ...ref(entry), parent, name }),
        trash: (entry: Ref, restore = false) => mutate("trash", { ...ref(entry), restore }),
        restore: (entry: Ref, version: number) => mutate("restore", { ...ref(entry), version }),
        open: (resource: string) => open("open", resource),
        exportDrive,
    };
}
export type DriveClient = ReturnType<typeof driveClient>;

export function sizeLabel(bytes: number, locale: string) {
    const unit = bytes < 1024 ? "byte" : bytes < 1024 ** 2 ? "kilobyte" : bytes < 1024 ** 3 ? "megabyte" : bytes < 1024 ** 4 ? "gigabyte" : "terabyte";
    const scale = bytes < 1024 ? 1 : bytes < 1024 ** 2 ? 1024 : bytes < 1024 ** 3 ? 1024 ** 2 : bytes < 1024 ** 4 ? 1024 ** 3 : 1024 ** 4;
    return new Intl.NumberFormat(locale, { style: "unit", unit, maximumFractionDigits: 1 }).format(bytes / scale);
}
