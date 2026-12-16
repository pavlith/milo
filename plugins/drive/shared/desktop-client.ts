import type { connect, ResourceIcon } from "@milo-platform/plugin-ui";
import { ownedClient } from "@milo-platform/plugin-ui/workspace";
import { driveClient, owner, type Entry, type Directory } from "./client";

export type Bridge = Awaited<ReturnType<typeof connect>>;
export type Layout = "table" | "list" | "grid";
export type DriveColumn = "name" | "size" | "type" | "created" | "updated";
export const driveColumns: readonly DriveColumn[] = ["name", "size", "type", "created", "updated"];
export const defaultDriveColumns: DriveColumn[] = ["name", "size", "type", "updated"];
export type Preferences = {
    layout: Layout; columns: DriveColumn[]; foldersFirst: boolean; images: boolean; restoreFolder: boolean;
    confirmTrash: boolean; askDownload: boolean; downloadDir: string; lastFolder: string;
};
export type Account = { status: "disconnected" | "connected" | "authorization" | "network" | "rateLimit" | "access" | "keyring";
    login?: string; displayName?: string; used?: number; total?: number; picker: boolean };
export type SyncStatus = { state: "idle" | "waiting" | "scanning" | "paused" | "complete"; pages: number;
    lastStep?: number; lastComplete?: number; capped: boolean; error?: string };
export type Operation = "mkdir" | "rename" | "move" | "copy" | "trash" | "restore" | "publish" | "unpublish";
export type Transfer = { id: string; name: string; direction: "uploadFiles" | "download" | "pdf" | "copy" | "move";
    state: "queued" | "running" | "completed" | "cancelled" | "failed"; done: number; total: number; error?: string };
export type DesktopList = { resource: string; after?: string; sort?: string; folders?: boolean; mixed?: boolean; search?: string; global?: boolean };
export type Preview = { mime: string; data: string; next: number; size: number; ticket?: string };

export const cloudRoot = "yandex";
export const cloudTrash = "yandex-trash";
export const cloudShared = "yandex-shared";
export const cloudRecent = "yandex-recent";
export const isCloud = (id: string) => id === cloudRoot || id === cloudTrash || id === cloudShared || id === cloudRecent || id.startsWith("yd:");
export const isCloudEntry = (id: string) => id.startsWith("yd:");
export const rootFor = (id: string) => isCloud(id) ? cloudRoot : "root";

export class DriveError extends Error {
    constructor(readonly reason: string) { super(reason); }
}

export function desktopClient(bridge: Bridge) {
    const { query } = ownedClient(owner, bridge);
    const local = driveClient(bridge, (id, version, signal) =>
        bridge.saveFile(owner + ".version-file", id, { version }, signal));
    async function request<T>(operation: string, input: Record<string, unknown> = {}, signal?: AbortSignal) {
        const response = await query<{ value: T; error?: string }>("desktop-" + operation, input, signal);
        if (response.error) throw new DriveError(response.error);
        return response.value;
    }
    const change = async <T>(operation: string, input: Record<string, unknown> = {}) => {
        const value = await request<T>(operation, input);
        bridge.dataChanged();
        return value;
    };
    return {
        local,
        open: local.open,
        list: (input: DesktopList, signal?: AbortSignal) => request<Directory>("list", input, signal),
        entry: (resource: string, signal?: AbortSignal) => request<Entry>("entry", { resource }, signal),
        account: (signal?: AbortSignal) => request<Account>("account", {}, signal),
        syncStatus: (signal?: AbortSignal) => request<SyncStatus>("sync-status", {}, signal),
        preferences: (signal?: AbortSignal) => request<Preferences>("preferences", {}, signal),
        setPreferences: (patch: Partial<Preferences>) => change<Preferences>("preferences", { patch }),
        remember: (lastFolder: string) => request<Preferences>("preferences", { patch: { lastFolder } }),
        beginAuth: (clientID: string) => request<string>("auth-begin", { clientID }),
        finishAuth: (code: string, clientSecret = "") => change<void>("auth-finish", { code, clientSecret }),
        disconnect: () => change<void>("disconnect"),
        clearCache: () => change<void>("clear-cache"),
        startOperation: (operation: Operation, entries: Entry[], parent?: string, name?: string) =>
            request<string>("operation", { operation, entries: entries.map(({id, revision}) => ({id, revision})), parent, name }),
        operationStatus: (id: string, signal?: AbortSignal) =>
            request<{done: boolean; error?: string; entry?: Entry}>("operation-status", { id }, signal),
        copyBetween: (entries: Entry[], parent: string, operation: "copy" | "move" = "copy") =>
            change<void>("transfer-copy", { operation, entries: entries.map(({id, revision}) => ({id, revision})), parent }),
        beginTransfer: (direction: Exclude<Transfer["direction"], "copy" | "move">, resource: string) =>
            request<void>("transfer-begin", { direction, resource }),
        transfers: (signal?: AbortSignal) => request<Transfer[]>("transfers", {}, signal),
        transferCommand: (id: string, command: "cancel" | "retry") =>
            request<void>("transfer-command", { id, command }),
        preview: (resource: string, thumbnail: boolean, ticket = "", offset = 0, signal?: AbortSignal) =>
            request<Preview>("preview", { resource, thumbnail, ticket, offset }, signal),
        openFile: (resource: string) => request<void>("open-file", { resource }),
        openLink: (resource: string) => request<void>("open-link", { resource }),
        title: (name: string, icon: ResourceIcon) => {
            const title = Array.from(name).slice(0, 120).join("");
            bridge.setResourceTitle({ en: title, ru: title }, icon);
        },
    };
}

export type DesktopClient = ReturnType<typeof desktopClient>;
