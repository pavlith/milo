import { get } from "svelte/store";
import type { ContributionRegistry } from "$lib/contributions";
import type { EditorChoice, EditorWorkspace } from "$lib/editors/model";
import { actionIDs } from "../action/ids";
import type { Action, Translate } from "../action/registry";
import { registerWorkbenchSearch } from "../../workbench/shared/search";
import type { SettingsState } from "../settings/state";
import { rankMatches, searchTerms } from "./fuzzy.ts";

export function registerBuiltinSearch(
    registry: ContributionRegistry,
    actionList: () => readonly Action[],
    choices: () => readonly EditorChoice[],
    workspace: () => EditorWorkspace,
    preferences: () => SettingsState,
    translate: () => Translate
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
                    description: t("settings.extensionPages"),
                    details: [page.owner, t(page.extensionName), page.description && t(page.description)].join(" "),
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
