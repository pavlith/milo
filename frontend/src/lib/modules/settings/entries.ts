import { sortBy } from "@milo-platform/view/sorting";
import { filterByText, searchTerms } from "@milo-platform/view/filtering";
import { groupBy } from "@milo-platform/view/grouping";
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
        entries: sortBy([...entries.values()], entry => entry.schema.id, (a, b) => a.localeCompare(b)),
    };
}

export function filterSettings(entries: readonly Setting[], query: string, translate: (key: string) => string) {
    const words = settingsSearchTerms(query);
    return filterByText(entries, words, ({ schema }) => [
            schema.id,
            translate("settings.category." + schema.category),
            translate(schema.label),
            translate(schema.description ?? ""),
            ...(schema.options ?? []).map((option) => translate("settings.option." + option)),
        ].join(" "));
}

export function settingsSearchTerms(query: string) {
    return searchTerms(query);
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
    return filterByText(pages, terms, ({ id, title, owner, pluginName, description }) =>
        [translate(title), id, owner, translate(pluginName), description && translate(description)].join(" ")
    );
}

export function filterSettingsSections(pages: readonly SettingsPage[], query: string, translate: Translate) {
    const terms = settingsSearchTerms(query);
    return pages.flatMap(page => filterByText(page.sections ?? [], terms, section =>
        [translate(page.title), translate(page.pluginName), translate(section.title), section.id].join(" ")
    ).map(section => ({ page, section })));
}

export function groupSettings(entries: readonly Setting[]) {
    return groupBy(entries, entry => entry.schema.category);
}

/** Unknown plugin-defined option values remain readable without a Core translation. */
export function settingOptionLabel(value: string, translate: (key: string) => string) {
    const key = "settings.option." + value;
    const label = translate(key);
    return label === key ? value : label;
}

/** Desktop presentation order is independent of the persistent schema IDs. */
export function desktopSettingsCategories(categories: readonly string[]) {
    const preferred = ["general", "appearance", "workbench"];
    return [...preferred.filter((category) => categories.includes(category)),
        ...categories.filter((category) => !preferred.includes(category))];
}

export function desktopGeneralGroups(entries: readonly Setting[]) {
    const diagnostics = entries.filter(({ schema }) => schema.id.startsWith("logger."));
    const preferences = entries.filter(({ schema }) => !schema.id.startsWith("logger."));
    const preferred = ["settings.general.language", "settings.general.notification-toasts"];
    const priority = (entry: Setting) => {
        const index = preferred.indexOf(entry.schema.id);
        return index === -1 ? preferred.length : index;
    };
    return [
        { title: "settings.group.preferences", entries: preferences.toSorted((a, b) => priority(a) - priority(b)) },
        { title: "settings.group.diagnostics", entries: diagnostics },
    ].filter(({ entries }) => entries.length);
}
