import { get } from "svelte/store";
import type { ContributionRegistry } from "@pavlith/ide/runtime/contributions";
import type { EditorChoice, EditorWorkspace } from "@pavlith/ide/runtime/editors/model";
import { actionIDs } from "@pavlith/ide/runtime/actions/ids";
import type { Action, Translate } from "@pavlith/ide/runtime/actions/registry";
import { registerWorkbenchSearch } from "@pavlith/ide/runtime/shared/search";
import type { SettingsResult } from "../settings/entries";
import type { SettingsState } from "../settings/state";
import { rankMatches, searchTerms } from "@pavlith/ide/runtime/search/fuzzy";

export function registerBuiltinSearch(
    registry: ContributionRegistry,
    actionList: () => readonly Action[],
    choices: () => readonly EditorChoice[],
    workspace: () => EditorWorkspace,
    preferences: () => SettingsState,
    translate: () => Translate,
    desktopIndex?: () => SettingsResult[]
) {
    const workbench = registerWorkbenchSearch(registry, actionList, choices, workspace, translate);
    const settings = registry.register(
        "milo.settings",
        "searchProvider",
        {
            id: "milo.settings.preferences",
            label: "tab.settings",
            scope: "settings",
            limit: 16,
            timeoutMS: 250,
        },
        {
            query: (query, limit) => {
                const state = preferences();
                if (!query) return [];
                if (desktopIndex) {
                    return rankMatches(desktopIndex(), searchTerms(query), item =>
                        [item.title, item.description, item.id, ...item.options ?? []]
                    ).slice(0, limit).map(item => {
                        const args: Record<string, string> = { [item.page ? "page" : "category"]: item.category };
                        if (item.section) args.section = item.section;
                        return { id: item.id, title: item.title, description: item.description,
                            resource: item.id, action: { id: actionIDs.settings, args } };
                    });
                }
                const t = translate();
                const candidates = (state.status === "ready" ? state.value.entries ?? [] : []).map(({ schema }) => ({
                    id: schema.id,
                    title: t(schema.label),
                    description: t("settings.category." + schema.category),
                    details: [t(schema.description ?? ""), ...(schema.options ?? []).map((option) => t("settings.option." + option))].join(" "),
                    resource: schema.id,
                    action: { id: actionIDs.settings, args: { category: schema.category } },
                }));
                const pages = get(registry.settingsPages).map((page) => ({
                    id: page.id,
                    title: t(page.title),
                    description: t("settings.pluginPages"),
                    details: [page.owner, t(page.pluginName), page.description && t(page.description)].join(" "),
                    resource: page.id,
                    action: { id: actionIDs.settings, args: { page: page.id } },
                }));
                return rankMatches([...candidates, ...pages], searchTerms(query), (item) => [
                    item.title, item.description, item.details, item.resource,
                ]).slice(0, limit).map(({ details: _details, ...item }) => item);
            },
        }
    );
    return () => {
        void settings();
        void workbench();
    };
}
