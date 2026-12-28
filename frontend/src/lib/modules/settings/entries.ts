import { themeID } from "./ids.ts";
import { sortBy } from "@milo-platform/view/sorting";
import { filterByText, searchTerms } from "@milo-platform/view/filtering";
import { groupBy } from "@milo-platform/view/grouping";
import type { Translate } from "../../i18n.ts";
import type { SettingsPage } from "@pavlith/ide/runtime/contributions";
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

function settingGroup(schema: Setting["schema"]) {
    return schema.id.startsWith("logger.")
        ? "settings.group.diagnostics" : "settings.group.preferences";
}

export function desktopGeneralGroups(entries: readonly Setting[]) {
    const diagnostics = entries.filter(({ schema }) => settingGroup(schema) === "settings.group.diagnostics");
    const preferences = entries.filter(({ schema }) => settingGroup(schema) === "settings.group.preferences");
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

export interface SettingsResult {
    id: string;
    title: string;
    description: string;
    category: string;
    page?: boolean;
    plugin?: boolean;
    section?: string;
    group?: string;
    options?: string[];
    owner?: string;
}

type AppearanceField = { id: string; groupID: string; group: string; name: string; options?: readonly { label: string }[] };

export function desktopSettingsEntries(entries: readonly Setting[]) {
    return entries.filter(({ schema }) => schema.kind !== "text" && schema.id !== themeID);
}

export function settingsIndex(entries: readonly Setting[], pages: readonly SettingsPage[],
    appearance: readonly AppearanceField[], t: Translate): SettingsResult[] {
    const results: SettingsResult[] = [];
    const category = (id: string) => t("settings.category." + id);
    const groups = new Set<string>();
    function addGroup(id: string, section: string, title: string) {
        const key = id + "." + section;
        if (groups.has(key)) return;
        groups.add(key);
        results.push({ id: key, category: id, section, title, description: category(id) });
    }
    for (const { schema } of desktopSettingsEntries(entries)) {
        const group = schema.category === "general" ? settingGroup(schema) : "settings.group.preferences";
        addGroup(schema.category, group, t(group));
        results.push({
            id: schema.id, category: schema.category, section: schema.id, title: t(schema.label),
            description: [category(schema.category), t(group), schema.description && t(schema.description)].filter(Boolean).join(" · "),
            options: schema.kind === "choice" ? schema.options?.map(value => settingOptionLabel(value, t)) :
                [t("settings.enabled"), t("settings.disabled")],
        });
    }
    for (const field of appearance) {
        const theme = field.id === "theme";
        if (field.id !== field.groupID) addGroup("appearance", field.groupID, field.group);
        results.push({
            id: "settings.appearance." + field.id, category: "appearance", section: field.id, title: field.name,
            description: [category("appearance"), field.group, theme && t("settings.theme"), theme && t("settings.theme.description")].filter(Boolean).join(" · "),
            options: field.options?.map(option => option.label),
        });
    }
    for (const page of pages) {
        const base = { category: page.id, owner: page.owner, page: true, plugin: page.category !== "core" };
        const path = [...new Set([t(page.pluginName), t(page.title)])].join(" · ");
        results.push({ ...base, id: page.id, title: t(page.title),
            description: [t(page.pluginName), page.description && t(page.description)].filter(Boolean).join(" · ") });
        for (const group of page.sections ?? []) {
            for (const item of [group, ...group.fields ?? []]) {
                results.push({ ...base, id: page.id + "." + item.id, section: item.id, group: group.id,
                    title: t(item.title), options: item.options?.map(option => t(option)),
                    description: [path, item !== group && t(group.title), item.description && t(item.description)].filter(Boolean).join(" · ") });
            }
        }
    }
    return results;
}

export function searchSettings(index: readonly SettingsResult[], query: string) {
    return filterByText(index, settingsSearchTerms(query), result =>
        [result.id, result.title, result.description, result.owner, result.group, ...result.options ?? []].join(" "));
}
