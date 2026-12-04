import type { Translate } from "../../i18n.ts";
import type { SettingsPage } from "@milo-platform/workbench/contributions";
import type { PreferenceStorage } from "../../platform/types.ts";
import type { Change, Setting, Snapshot } from "../../../../bindings/github.com/pavlith/milo/services/settings/models";

export function applySettings(snapshot: Snapshot, change: Change): Snapshot {
    const entries = new Map(snapshot.entries?.map((entry) => [entry.schema.id, entry]));
    for (const id of change.removed ?? []) entries.delete(id);
    for (const entry of change.upsert ?? []) entries.set(entry.schema.id, entry);
    return {
        revision: change.revision,
        entries: [...entries.values()].sort((a, b) => a.schema.id.localeCompare(b.schema.id)),
    };
}

export function filterSettings(entries: readonly Setting[], query: string, translate: (key: string) => string) {
    const words = settingsSearchTerms(query);
    if (!words.length) return entries;
    return entries.filter(({ schema }) => {
        const text = [
            schema.id,
            translate("settings.category." + schema.category),
            translate(schema.label),
            translate(schema.description ?? ""),
            ...(schema.options ?? []).map((option) => translate("settings.option." + option)),
        ]
            .join(" ")
            .toLowerCase();
        return words.every((word) => text.includes(word));
    });
}

export function settingsSearchTerms(query: string) {
    return query.trim().toLowerCase().split(/\s+/).filter(Boolean);
}

export function highlightSettingMatch(text: string, terms: readonly string[]) {
    if (!terms.length) return [{ text, match: false }];
    const escaped = terms
        .toSorted((a, b) => b.length - a.length)
        .map((term) => term.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"));
    const pattern = new RegExp("(" + escaped.join("|") + ")", "gi");
    return text.split(pattern).map((text, index) => ({ text, match: index % 2 === 1 }));
}

export const settingsCategoryKey = "milo.workbench.settings-category";

export function loadSettingsCategory(storage: Pick<PreferenceStorage, "getItem">) {
    try {
        return storage.getItem(settingsCategoryKey) || "general";
    } catch {
        return "general";
    }
}

export function saveSettingsCategory(category: string, storage: Pick<PreferenceStorage, "setItem">) {
    try {
        storage.setItem(settingsCategoryKey, category);
    } catch {
        // Category navigation remains available without storage.
    }
}

export function availableSettingsCategory(categories: readonly string[], selected: string) {
    return categories.includes(selected)
        ? selected
        : categories.includes("general")
          ? "general"
          : (categories[0] ?? "general");
}

export function filterSettingsPages(pages: readonly SettingsPage[], query: string, translate: Translate) {
    const terms = settingsSearchTerms(query);
    return pages.filter(({ id, title, owner, extensionName, description }) => {
        const text = [translate(title), id, owner, translate(extensionName), description && translate(description)].join(" ").toLowerCase();
        return terms.every((term) => text.includes(term));
    });
}
