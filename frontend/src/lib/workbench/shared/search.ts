import type { ContributionRegistry } from "../../contributions.ts";
import type { EditorChoice, EditorWorkspace } from "../../editors/model.ts";
import { actionIDs, workbenchOwner } from "../../modules/action/ids.ts";
import { titleOf, type Action, type ActionRegistry, type Translate } from "../../modules/action/registry.ts";
import { rankMatches, searchTerms } from "../../modules/search/fuzzy.ts";

// Shared command ranking; the caller owns presentation, history and context.
export function rankWorkbenchActions(
    actions: ActionRegistry,
    catalog: readonly Action[],
    translate: Translate,
    terms: readonly string[],
    owner = "",
    priority: (item: { id: string; owner: string }) => number = () => 0
) {
    const candidates = catalog
        .filter((action) => action.listed !== false && actions.status({ id: action.id }, owner) === "enabled")
        .map(({ id, owner, title, description, category, icon, binding }) => ({
            id, owner, title: titleOf(title, translate),
            description: description && translate(description),
            category: category && translate(category), icon, binding,
        }));
    return rankMatches(candidates, terms, (item) => [item.title, item.description, item.category, item.id], priority);
}

export function registerWorkbenchSearch(
    registry: ContributionRegistry,
    actionList: () => readonly Action[],
    choices: () => readonly EditorChoice[],
    workspace: () => EditorWorkspace,
    translate: () => Translate
) {
    const { actions } = registry;
    return registry.activate(workbenchOwner, (add) => {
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
                    return rankWorkbenchActions(actions, actionList(), t, searchTerms(query), workbenchOwner)
                        .slice(0, limit).map(({ id, title, description, icon }) => ({
                            id, title, description, icon, action: { id },
                        }));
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
}
