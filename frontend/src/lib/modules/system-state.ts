import type { SystemServices } from "$lib/platform/system";
import type { MobileLifecycle } from "$lib/platform/types";
import type { WorkbenchRuntime } from "@milo-platform/workbench/shared/runtime";
import { createContext } from "svelte";
import { derived } from "svelte/store";
import type { DisplayText } from "@milo-platform/workbench/model/text";
import { createLogProjection } from "./logger/state";
import { notificationStore } from "./notify/state";
import { createSettingsState } from "./settings/state";
import { createTaskProjection } from "./task/state";

export function createSystemState(
    services: SystemServices,
    { actions, contributions, lifetime }: WorkbenchRuntime,
    presentation?: MobileLifecycle
) {
    const settings = createSettingsState(services.settings, presentation);
    const notificationSources = derived([contributions.activities, contributions.settingsPages], ([activities, pages]) => {
        const sources = new Map<string, DisplayText>();
        for (const { owner, title } of activities) if (!owner.startsWith("milo.")) sources.set(owner, title);
        for (const { owner, pluginName } of pages) sources.set(owner, pluginName);
        return sources;
    });
    const { notifications, openNotificationAction, dispose } = notificationStore(
        actions, services.notify, settings.settings, presentation, presentation ? undefined : notificationSources
    );
    lifetime.add(dispose);
    return {
        ...settings,
        notifications,
        notificationSources,
        openNotificationAction,
        output: createLogProjection(services.logger, presentation),
        tasks: createTaskProjection(services.tasks, presentation),
        notificationAPI: services.notify.connect,
        taskAPI: services.tasks.connect,
    };
}

export const [useSystemState, provideSystemState] = createContext<ReturnType<typeof createSystemState>>();
