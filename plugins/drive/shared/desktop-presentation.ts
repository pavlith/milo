import type { LocalAction } from "@milo-platform/ui/action-menu";
import Download from "@lucide/svelte/icons/download";
import Copy from "@lucide/svelte/icons/copy";
import FolderInput from "@lucide/svelte/icons/folder-input";
import Link from "@lucide/svelte/icons/link";
import LinkOff from "@lucide/svelte/icons/link-2-off";
import Pencil from "@lucide/svelte/icons/pencil";
import Plus from "@lucide/svelte/icons/folder-plus";
import Trash from "@lucide/svelte/icons/trash-2";
import Rotate from "@lucide/svelte/icons/rotate-ccw";
import Open from "@lucide/svelte/icons/arrow-up-right";
import type { Entry } from "./client";
import { cloudRecent, cloudRoot, cloudShared, cloudTrash, DriveError, isCloud, type Operation } from "./desktop-client";
import type { Key, Translate } from "./i18n";
import dictionary from "../locale/en.json";

export function errorLabel(error: unknown, t: Translate) {
    const key = error instanceof DriveError && Object.hasOwn(dictionary, error.reason)
        ? error.reason as Key : "actionFailed";
    return t(key);
}

export function resourceKey(resource: string): Key | undefined {
    switch (resource) {
        case cloudRoot: return "yandex";
        case cloudRecent: return "recent";
        case cloudShared: return "shared";
        case cloudTrash: return "trash";
        case "root": return "localFiles";
        case "trash": return "localTrash";
    }
}

export function entryActions(entry: Entry, t: Translate, choose: (operation: Operation) => void,
    open?: () => void, download?: () => void, newFolder = false): LocalAction[] {
    if (entry.trashed) return [{ id: "restore", label: t("restoreTrash"), glyph: Rotate, run: () => choose("restore") }];
    const cloud = isCloud(entry.id);
    return [
        ...(open ? [{ id: "open", label: t("open"), glyph: Open, run: open }] : []),
        ...(download && entry.kind === "file" ? [{ id: "download", label: t("download"), glyph: Download, run: download }] : []),
        ...(newFolder && entry.kind === "folder" ? [{ id: "mkdir", label: t("newFolder"), glyph: Plus, run: () => choose("mkdir") }] : []),
        { id: "rename", label: t("rename"), glyph: Pencil, run: () => choose("rename") },
        { id: "copy", label: t("copy"), glyph: Copy, run: () => choose("copy") },
        { id: "move", label: t("move"), glyph: FolderInput, run: () => choose("move") },
        ...(cloud ? [{ id: "public", label: t("publish"), glyph: Link, run: () => choose("publish") },
            ...(entry.publicURL ? [{ id: "unpublish", label: t("unpublish"), glyph: LinkOff, run: () => choose("unpublish") }] : [])] : []),
        { id: "trash", label: t("moveToTrash"), glyph: Trash, destructive: true, run: () => choose("trash") },
    ];
}

export function readState(raw?: string): Record<string, unknown> {
    try {
        const value: unknown = JSON.parse(raw ?? "null");
        if (value && typeof value === "object" && !Array.isArray(value)) return value as Record<string, unknown>;
    } catch { /* Start with defaults if the previous state is unavailable. */ }
    return {};
}
