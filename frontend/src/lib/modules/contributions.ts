import type { ContributionRegistry } from "$lib/contributions";
import { Bell, ListTodo, Settings, Terminal } from "@lucide/svelte";
import { get } from "svelte/store";
import { actionIDs, workbenchOwner } from "./action/ids";
import type { Action } from "./action/registry";
import NotificationCenter from "./notify/center.svelte";
import { notificationCenterOpen } from "./notify/state";
import SettingsDialog from "./settings/settings-dialog.svelte";
import { selectedSettingsCategory, settings, settingsOpen } from "./settings/state";
import TaskProgress from "./task/footer.svelte";

const output = "milo.logger.output";
const tasks = "milo.task.tasks";
const taskActivity = "milo.task.activity";
const available: Action["available"] = ({ layer }) => layer !== "modal";

export function registerSystemContributions(
    registry: ContributionRegistry,
    panel: { show: (id: string) => void; isShowing: (id: string) => boolean }
) {
    const disposeSettings = registry.activate("milo.settings", (add) => {
        add(
            "activity",
            {
                id: "milo.settings.activity",
                title: "tab.settings",
                placement: "footer",
                action: { id: actionIDs.settings },
            },
            { icon: Settings }
        );
        add(
            "view",
            { id: "milo.settings.dialog", title: "tab.settings", region: "overlay" },
            { component: SettingsDialog }
        );
        add(
            "action",
            { id: actionIDs.settings, title: "tab.settings", delegates: [workbenchOwner] },
            {
                icon: Settings,
                formatTitle: (t) => t("workbench.command.open", t("tab.settings")),
                available,
                validate: (args) => {
                    if (!Object.keys(args).length) return true;
                    const state = get(settings);
                    return (
                        Object.keys(args).length === 1 &&
                        state.status === "ready" &&
                        !!state.value.entries?.some(({ schema }) => schema.category === args.category)
                    );
                },
                run: ({ category }) => {
                    if (category) selectedSettingsCategory.set(category);
                    settingsOpen.set(true);
                },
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
            { id: actionIDs.output, title: "output.title", delegates: [workbenchOwner] },
            {
                icon: Terminal,
                available,
                run: () => panel.show(output),
            }
        );
    });

    const disposeTasks = registry.activate("milo.task", (add) => {
        add("activity", { id: taskActivity, title: "task.title" }, { icon: ListTodo });
        add(
            "view",
            {
                id: "milo.task.navigation",
                title: "task.title",
                activity: taskActivity,
                action: { id: actionIDs.tasks },
            },
            {
                icon: ListTodo,
                isActive: () => panel.isShowing(tasks),
            }
        );
        add(
            "panel",
            { id: tasks, title: "task.title", order: 10 },
            {
                icon: ListTodo,
                load: () => import("./task/panel.svelte"),
            }
        );
        add("statusItem", { id: "milo.task.progress", title: "task.title" }, { component: TaskProgress });
        add(
            "action",
            { id: actionIDs.tasks, title: "task.title", delegates: ["*"] },
            {
                icon: ListTodo,
                available,
                run: () => panel.show(tasks),
            }
        );
    });

    const disposeNotify = registry.activate("milo.notify", (add) => {
        add(
            "statusItem",
            { id: "milo.notify.center", title: "notify.title", order: 10 },
            { component: NotificationCenter }
        );
        add(
            "action",
            { id: actionIDs.notifications, title: "notify.title", delegates: [workbenchOwner] },
            {
                icon: Bell,
                available,
                run: () => notificationCenterOpen.set(true),
            }
        );
    });

    return () => {
        for (const dispose of [disposeNotify, disposeTasks, disposeLogger, disposeSettings]) void dispose();
    };
}
