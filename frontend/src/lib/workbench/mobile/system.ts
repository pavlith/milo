import { get } from "svelte/store";
import type { Setting } from "../../../../bindings/github.com/pavlith/milo/services/settings/models";
import type { ContributionRegistry } from "@milo-platform/workbench/contributions";
import { actionIDs, workbenchOwner } from "@milo-platform/workbench/actions/ids";
import type { ActionIcon } from "@milo-platform/workbench/actions/registry";
import { editorStatusID } from "../../modules/settings/ids.ts";

export const notificationsId = "milo.notify.center";
export const tasksId = "milo.task.tasks";
export const outputId = "milo.logger.output";

export function mobileSetting({ schema }: Setting) {
    return schema.id !== editorStatusID;
}

export function registerMobileSystem(
    registry: ContributionRegistry,
    open: (id: string) => void,
    settingsId: string,
    settings: () => readonly Setting[],
    selectCategory: (category: string | undefined) => void,
    icons: Partial<Record<"settings" | "notifications" | "tasks" | "output", ActionIcon>>,
    openSettingsPage: (id: string) => void
) {
    const available = ({ layer }: { layer: string }) => layer !== "modal";
    registry.register(
        "milo.settings",
        "action",
        { id: actionIDs.settings, title: "tab.settings", delegates: [workbenchOwner] },
        {
            icon: icons.settings,
            available,
            validate: (args) =>
                !Object.keys(args).length ||
                (Object.keys(args).length === 1 && (args.page
                    ? get(registry.settingsPages).some(({ id }) => id === args.page)
                    : settings().some(({ schema }) => schema.category === args.category))),
            run: ({ category, page }) => {
                if (page) return openSettingsPage(page);
                selectCategory(category);
                open(settingsId);
            },
        }
    );

    for (const { owner, id, action, title, icon, load, delegates } of [
        {
            owner: "milo.notify",
            id: notificationsId,
            action: actionIDs.notifications,
            title: "notify.title",
            icon: icons.notifications,
            load: () => import("./screens/notifications.svelte"),
            delegates: [workbenchOwner],
        },
        {
            owner: "milo.task",
            id: tasksId,
            action: actionIDs.tasks,
            title: "task.title",
            icon: icons.tasks,
            load: () => import("./screens/tasks.svelte"),
            delegates: ["*"],
        },
        {
            owner: "milo.logger",
            id: outputId,
            action: actionIDs.output,
            title: "output.title",
            icon: icons.output,
            load: () => import("./screens/output.svelte"),
            delegates: [workbenchOwner],
        },
    ]) {
        registry.activate(owner, (add) => {
            add("mobileDestination", { id, title, placement: "screen" }, { icon, load });
            add("action", { id: action, title, delegates }, { icon, available, run: () => open(id) });
            if (id === outputId) {
                add(
                    "headerAction",
                    { id: id + ".header", title, mobileDestination: settingsId, action: { id: action } },
                    { icon }
                );
            }
        });
    }
}
