import type { ContributionRegistry } from "@pavlith/ide/runtime/contributions";
import type { PreferenceStorage } from "$lib/platform/types";
import { Bell, ListTodo, Settings, Terminal } from "@lucide/svelte";
import type { Component } from "svelte";
import { get } from "svelte/store";
import { actionIDs, workbenchOwner } from "@pavlith/ide/runtime/actions/ids";
import type { Action } from "@pavlith/ide/runtime/actions/registry";
import NotificationCenter from "./notify/center.svelte";
import { notificationCenterOpen } from "./notify/desktop";
import SettingsDialog from "./settings/settings-dialog.svelte";
import { appearanceDefaults } from "@pavlith/ide/appearance";
import { createSettingsNavigation } from "./settings/dialog";
import type { createSettingsState } from "./settings/state";
import TaskProgress from "./task/footer.svelte";

const output = "milo.logger.output";
const tasks = "milo.task.tasks";
const available: Action["available"] = ({ layer }) => layer !== "modal";

export function registerSystemContributions(
    registry: ContributionRegistry,
    showPanel: (id: string) => void,
    preferences: PreferenceStorage,
    settings: ReturnType<typeof createSettingsState>["settings"]
) {
    const navigation = createSettingsNavigation(preferences);
    const settingsDialog: Component = (anchor) => SettingsDialog(anchor, { ...navigation, pages: registry.settingsPages });
    const disposeSettings = registry.activate("milo.settings", (add) => {
        add(
            "activity",
            {
                id: "milo.settings.activity",
                order: 100,
                title: "tab.settings",
                placement: "footer",
                action: { id: actionIDs.settings },
            },
            { icon: Settings }
        );
        add(
            "view",
            { id: "milo.settings.dialog", title: "tab.settings", kind: "custom", region: "overlay" },
            { component: settingsDialog }
        );
        add(
            "action",
            {
                id: actionIDs.settings,
                title: "tab.settings",
                delegates: [workbenchOwner, "milo.agent"],
                binding: { key: ",", code: "Comma", editable: true },
            },
            {
                icon: Settings,
                formatTitle: (t) => t("workbench.command.open", t("tab.settings")),
                available,
                validate: (args) => {
                    if (!Object.keys(args).length) return true;
                    const { section, page, category } = args;
                    if (Object.keys(args).length !== (section ? 2 : 1)) return false;
                    if (page) return get(registry.settingsPages).some(item => item.id === page &&
                        (!section || item.sections?.some(group => group.id === section || group.fields?.some(field => field.id === section))));
                    const state = get(settings);
                    return state.status === "ready" && !!state.value.entries?.some(({ schema }) =>
                        schema.category === category && (!section || schema.id === section ||
                            (category === "appearance" && (section === "userThemes" || Object.hasOwn(appearanceDefaults, section)))));
                },
                run: ({ category, page, section }) => navigation.openCategory(page || category, section),
            }
        );
    });

    const disposeLogger = registry.activate("milo.logger", (add) => {
        add(
            "panel",
            { id: output, title: "output.title", toolbar: true },
            {
                icon: Terminal,
                load: () => import("./logger/output.svelte"),
            }
        );
        add(
            "action",
            { id: actionIDs.output, title: "output.title", delegates: [workbenchOwner, "milo.agent"] },
            {
                icon: Terminal,
                available,
                run: () => showPanel(output),
            }
        );
    });

    const disposeTasks = registry.activate("milo.task", (add) => {
        add(
            "panel",
            { id: tasks, title: "task.title", order: 10, toolbar: true },
            {
                icon: ListTodo,
                load: () => import("./task/panel.svelte"),
            }
        );
        add("statusItem", { id: "milo.task.progress", title: "task.title", pinned: true }, { component: TaskProgress });
        add(
            "action",
            { id: actionIDs.tasks, title: "task.title", delegates: ["*", "milo.agent"] },
            {
                icon: ListTodo,
                available,
                run: () => showPanel(tasks),
            }
        );
    });

    const disposeNotify = registry.activate("milo.notify", (add) => {
        add(
            "statusItem",
            { id: "milo.notify.center", title: "notify.title", order: 10, pinned: true },
            { component: NotificationCenter }
        );
        add(
            "action",
            { id: actionIDs.notifications, title: "notify.title", delegates: [workbenchOwner, "milo.agent"] },
            {
                icon: Bell,
                available,
                run: () => notificationCenterOpen.set(true),
            }
        );
    });

    return {
        navigation,
        dispose() {
            for (const dispose of [disposeNotify, disposeTasks, disposeLogger, disposeSettings]) void dispose();
        },
    };
}
