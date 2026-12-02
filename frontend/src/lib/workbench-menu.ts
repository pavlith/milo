import type { ContributionRegistry } from "./contributions.ts";
import { actionIDs, editorMenuActions, editorOpenAction, paneAction, workbenchOwner } from "./modules/action/ids.ts";
import type { ResizableRegion } from "./state.ts";

export function registerWorkbenchMenu(
    registry: ContributionRegistry,
    isDesktop: () => boolean,
    isOpen: (region: ResizableRegion) => boolean
) {
    const owner = workbenchOwner;
    const file = owner + ".file";
    const edit = owner + ".edit";
    const view = owner + ".view";
    const help = owner + ".help";
    const system = view + ".system";
    const disposeWorkbench = registry.activate(owner, (add) => {
        add("menu", { kind: "section", id: file, label: "workbench.menu.file", order: 100 }, {});
        add("menu", { kind: "section", id: edit, label: "workbench.menu.edit", order: 200 }, {});
        add("menu", { kind: "section", id: view, label: "workbench.menu.view", order: 300 }, {});
        add("menu", { kind: "section", id: help, label: "workbench.menu.help", order: 400 }, {});
        add("menu", { kind: "item", id: actionIDs.commands + ".menu", parent: file, action: actionIDs.commands }, {});
        add(
            "menu",
            { kind: "separator", id: file + ".quit-separator", parent: file, order: 900 },
            { visible: isDesktop }
        );
        add(
            "menu",
            { kind: "item", id: actionIDs.quit + ".menu", parent: file, action: actionIDs.quit, order: 910 },
            { visible: isDesktop }
        );
        for (const region of ["primary", "panel", "secondary"] as const) {
            const action = paneAction(region);
            add(
                "menu",
                { kind: "item", id: action + ".menu", parent: view, action, label: "workbench." + region },
                { checked: () => isOpen(region) }
            );
        }
        add("menu", { kind: "separator", id: view + ".editor-separator", parent: view, order: 100 }, {});
        for (const [index, action] of editorMenuActions.entries()) {
            add("menu", { kind: "item", id: action + ".menu", parent: view, action, order: 110 + index }, {});
        }
        add("menu", { kind: "group", id: system, parent: view, order: 200 }, {});
        const welcome = editorOpenAction("welcome");
        add("menu", { kind: "item", id: welcome + ".menu", parent: help, action: welcome, label: "tab.welcome" }, {});
    });

    const disposers = [disposeWorkbench];
    try {
        for (const [owner, action, parent, label] of [
            ["milo.settings", actionIDs.settings, edit, "tab.settings"],
            ["milo.logger", actionIDs.output, system],
            ["milo.task", actionIDs.tasks, system],
            ["milo.notify", actionIDs.notifications, system],
        ] as const) {
            disposers.push(
                registry.register(owner, "menu", { kind: "item", id: action + ".menu", parent, action, label }, {})
            );
        }
    } catch (error) {
        for (const dispose of disposers.reverse()) void dispose();
        throw error;
    }
    return () => {
        for (const dispose of disposers.toReversed()) void dispose();
    };
}
