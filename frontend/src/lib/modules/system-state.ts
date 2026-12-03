import type { SystemServices } from "$lib/platform/system";
import type { WorkbenchRuntime } from "$lib/workbench/shared/runtime";
import { createContext } from "svelte";
import { createLogProjection } from "./logger/state";
import { notificationStore } from "./notify/state";
import { createSettingsState } from "./settings/state";
import { createTaskProjection } from "./task/state";

export function createSystemState(services: SystemServices, { actions, lifetime }: WorkbenchRuntime) {
    const settings = createSettingsState(services.settings);
    const { notifications, dispose } = notificationStore(actions, services.notify, settings.settings);
    lifetime.add(dispose);
    return {
        ...settings,
        notifications,
        output: createLogProjection(services.logger),
        tasks: createTaskProjection(services.tasks),
        notificationAPI: services.notify.connect,
        taskAPI: services.tasks.connect,
    };
}

export const [useSystemState, provideSystemState] = createContext<ReturnType<typeof createSystemState>>();
