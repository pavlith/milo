import type { ContributionRegistry } from "$lib/contributions";
import type { EditorChoice, EditorWorkspace } from "$lib/editors/model";
import { actionIDs, workbenchOwner } from "../action/ids";
import { titleOf, type Action, type Translate } from "../action/registry";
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
    const { actions } = registry;
    const workbench = registry.activate(workbenchOwner, (add) => {
        add(
            "searchProvider",
            {
                id: workbenchOwner + ".actions",
                label: "workbench.search.actions",
                scope: "actions",
                limit: 16,
                timeoutMS: 250,
            },
            {
                query: (query, limit) => {
                    const t = translate();
                    if (!query) return [];
                    const candidates = actionList()
                        .filter(
                            ({ id, listed }) => listed !== false && actions.status({ id }, workbenchOwner) === "enabled"
                        )
                        .map(({ id, title, description, category, icon }) => ({
                            id,
                            title: titleOf(title, t),
                            description: description && t(description),
                            icon,
                            action: { id },
                            category: category && t(category),
                        }));
                    return rankMatches(candidates, searchTerms(query), (item) => [
                        item.title, item.description, item.category, item.id,
                    ]).slice(0, limit);
                },
            }
        );
        add(
            "searchProvider",
            {
                id: workbenchOwner + ".editors",
                label: "workbench.search.editors",
                scope: "editors",
                limit: 24,
                timeoutMS: 250,
            },
            {
                query: (query, limit) => {
                    const t = translate();
                    const { groups } = workspace();
                    const open = groups.flatMap(({ tabs }, index) =>
                        tabs.map((tab) => ({
                            id: "tab." + tab.id,
                            title: t(tab.title),
                            description: t("workbench.search.openTab", index + 1),
                            icon: tab.icon,
                            resource: tab.resource,
                            action: { id: actionIDs.focusTab, args: { tab: tab.id } },
                        }))
                    );
                    // An open editor is already reachable through its tab result.
                    const openResources = new Map<string, Set<string | undefined>>();
                    for (const { tabs } of groups) {
                        for (const tab of tabs) {
                            let resources = openResources.get(tab.editorTypeId);
                            if (!resources) openResources.set(tab.editorTypeId, resources = new Set());
                            resources.add(tab.resource);
                        }
                    }
                    const available = choices()
                        .filter((choice) => !openResources.get(choice.editorTypeId)?.has(choice.resource))
                        .map((choice) => ({
                            id: "editor." + choice.id,
                            title: t(choice.title),
                            description: t("workbench.search.openEditor"),
                            icon: choice.icon,
                            resource: choice.resource,
                            action: { id: actionIDs.openEditor, args: { choice: choice.id } },
                        }));
                    const candidates = [...open, ...available].filter(
                        (item) => actions.status(item.action, workbenchOwner) === "enabled"
                    );
                    return rankMatches(candidates, searchTerms(query), (item) => [
                        item.title, item.description, item.resource,
                    ], (item) => item.id.startsWith("tab.") ? 50 : 0).slice(0, limit);
                },
            }
        );
    });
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
                if (state.status !== "ready" || !query) return [];
                const t = translate();
                const candidates = (state.value.entries ?? []).map(({ schema }) => ({
                    id: schema.id,
                    title: t(schema.label),
                    description: t("settings.category." + schema.category),
                    details: [t(schema.description ?? ""), ...(schema.options ?? []).map((option) => t("settings.option." + option))].join(" "),
                    resource: schema.id,
                    action: { id: actionIDs.settings, args: { category: schema.category } },
                }));
                return rankMatches(candidates, searchTerms(query), (item) => [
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
