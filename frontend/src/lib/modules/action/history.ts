import type { PreferenceStorage } from "../../platform/types.ts";
import { validID } from "./registry.ts";

export interface CommandHistoryEntry {
    id: string;
    owner: string;
}

export const commandHistoryKey = "milo.workbench.command-history";
export const commandHistoryLimit = 30;

function uniqueEntries(entries: readonly unknown[]) {
    const result: CommandHistoryEntry[] = [];
    const seen = new Set<string>();
    for (const entry of entries) {
        if (!entry || typeof entry !== "object" || !("id" in entry) || !("owner" in entry)) continue;
        const { id, owner } = entry;
        if (typeof id !== "string" || typeof owner !== "string" || !validID(id) || !validID(owner) ||
            !id.startsWith(owner + ".")) continue;
        const key = commandKey({ id, owner });
        if (seen.has(key)) continue;
        seen.add(key);
        result.push({ id, owner });
        if (result.length === commandHistoryLimit) break;
    }
    return result;
}

export const commandKey = ({ id, owner }: CommandHistoryEntry) => owner + ":" + id;

export function loadCommandHistory(storage: Pick<PreferenceStorage, "getItem">): readonly CommandHistoryEntry[] {
    try {
        const value: unknown = JSON.parse(storage.getItem(commandHistoryKey) ?? "[]");
        return Array.isArray(value) ? uniqueEntries(value) : [];
    } catch {
        return [];
    }
}

export function rememberCommand(
    history: readonly CommandHistoryEntry[],
    entry: CommandHistoryEntry,
    storage: Pick<PreferenceStorage, "setItem">
): readonly CommandHistoryEntry[] {
    const next = uniqueEntries([entry, ...history]);
    try {
        storage.setItem(commandHistoryKey, JSON.stringify(next));
    } catch {
        // Keep the session's recents when persistence is unavailable.
    }
    return next;
}
