import type { SystemServices } from "$lib/platform/system";
import type { MobileLifecycle } from "$lib/platform/types";
import type { WorkbenchRuntime } from "@milo-platform/workbench/shared/runtime";
import { createContext } from "svelte";
import { createLogProjection } from "./logger/state";
import { notificationStore } from "./notify/state";
import { createSettingsState } from "./settings/state";
import { createTaskProjection } from "./task/state";

export function createSystemState(
    services: SystemServices,
    { actions, lifetime }: WorkbenchRuntime,
    presentation?: MobileLifecycle
) {
    const settings = createSettingsState(services.settings, presentation);
    const { notifications, dispose } = notificationStore(actions, services.notify, settings.settings, presentation);
    lifetime.add(dispose);
    return {
        ...settings,
        notifications,
        output: createLogProjection(services.logger, presentation),
        tasks: createTaskProjection(services.tasks, presentation),
        notificationAPI: services.notify.connect,
        taskAPI: services.tasks.connect,
    };
}

export const [useSystemState, provideSystemState] = createContext<ReturnType<typeof createSystemState>>();
