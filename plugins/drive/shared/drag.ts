import { maxBytes, type Entry } from "./client";
import { DriveError, rootFor, type DesktopClient } from "./desktop-client";

export const batchLimit = 24;
const batchType = "application/x-milo-drive-batch";
const legacyType = "application/x-milo-drive";
const validID = /^(yd:)?[0-9a-f]{32}$/;

export function dragIDs(value: unknown): string[] {
    if (!Array.isArray(value) || !value.length || value.length > batchLimit ||
        !value.every(id => typeof id === "string" && validID.test(id))) return [];
    return [...new Set<string>(value)];
}

export function startDriveDrag(event: DragEvent, ids: string[]) {
    const data = event.dataTransfer;
    const valid = dragIDs(ids);
    if (!data || !valid.length) { event.preventDefault(); return; }
    data.effectAllowed = "copyMove";
    data.setData(batchType, JSON.stringify(valid));
    if (valid.length === 1) data.setData(legacyType, valid[0]);
}

export function hasDriveDrag(data: DataTransfer | null) {
    return !!data && (data.types.includes(batchType) || data.types.includes(legacyType));
}

export function readDriveDrag(data: DataTransfer | null): string[] {
    if (!data || !hasDriveDrag(data)) return [];
    try {
        const batch = data.getData(batchType);
        return dragIDs(batch ? JSON.parse(batch) : [data.getData(legacyType)]);
    } catch { return []; }
}

export function acceptDriveDrag(event: DragEvent) {
    if (!hasDriveDrag(event.dataTransfer)) return false;
    event.preventDefault();
    // Cross-surface drag payloads cannot be read until drop. Let the
    // confirmation dialog show the actual operation instead of promising move.
    return true;
}

export async function planDriveDrop(client: Pick<DesktopClient, "entry">, ids: string[], target: string, copy = false) {
    const valid = dragIDs(ids);
    if (!valid.length || valid.includes(target)) throw new DriveError("unsupported");
    const folder = await client.entry(target);
    if (folder.kind !== "folder" || folder.trashed) throw new DriveError("unsupported");
    const items: Entry[] = [];
    for (const id of valid) {
        const item = await client.entry(id);
        if (item.id !== id || item.trashed || item.id === target) throw new DriveError("unsupported");
        if (item.kind === "folder" && rootFor(item.id) === rootFor(target) && item.path && folder.path &&
            folder.path.startsWith(item.path.replace(/\/$/, "") + "/")) throw new DriveError("unsupported");
        items.push(item);
    }
    const sourceRoot = rootFor(items[0].id);
    if (items.some(item => rootFor(item.id) !== sourceRoot)) throw new DriveError("unsupported");
    const cross = sourceRoot !== rootFor(target);
    const operation = cross || copy ? "copy" as const : "move" as const;
    if (cross && items.some(item => item.kind === "file" && (item.size < 0 || item.size > maxBytes))) throw new DriveError("tooLarge");
    // Selecting a folder and one of its descendants would copy/move twice.
    const distinct = items.filter(item => !items.some(other => other.id !== item.id && other.kind === "folder" &&
        other.path && item.path?.startsWith(other.path.replace(/\/$/, "") + "/")));
    const result = operation === "move" ? distinct.filter(item => (item.parent || "root") !== target) : distinct;
    return { operation, entries: result };
}
