import { Events } from "@wailsio/runtime";
import { writable } from "svelte/store";
import { MiloSettingsChanged } from "../../../../bindings/events";
import type { Change, Setting, Snapshot } from "../../../../bindings/github.com/pavlith/milo/modules/settings/models";
import { backendStore } from "../backend-store";
import type { ProjectionState } from "../projection";
import { applySettings } from "./entries";

export const themeID = "settings.appearance.theme";
export const toastsID = "settings.general.notification-toasts";
export const editorStatusID = "settings.workbench.editor-status";

export const settingsOpen = writable(false);
export const selectedSettingsCategory = writable("general");

export const settingsAPI = () => import("../../../../bindings/github.com/pavlith/milo/modules/settings/workbench");

export const settings = backendStore<Snapshot, Change>(async () => {
    const api = await settingsAPI();
    return { load: api.List, listen: (receive) => Events.On(MiloSettingsChanged, ({ data }) => receive(data)) };
}, applySettings);

export function preference(state: SettingsState, id: string): Setting | undefined {
    return state.status === "ready" ? state.value.entries?.find(({ schema }) => schema.id === id) : undefined;
}

export type SettingsState = ProjectionState<Snapshot>;
