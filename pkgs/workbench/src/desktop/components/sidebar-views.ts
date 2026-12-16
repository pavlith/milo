import { validID, type ActionContext } from "../../runtime/actions/registry.ts";
import type { ViewDescriptor } from "../../runtime/contributions.ts";
import type { PreferenceStorage } from "../../runtime/model/platform.ts";

export function sidebarViews(views: readonly ViewDescriptor[], context: ActionContext) {
    return views.filter((view) => {
        const location = view.region ?? "primary";
        return location !== "overlay" && (view.when?.({ location, activity: view.activity, actionContext: context }) ?? true);
    });
}

const storageKey = "milo.workbench.collapsedViews";

export interface ViewState {
    collapsed: ReadonlySet<string>;
}

export function loadViewState(storage: PreferenceStorage): ViewState {
    try {
        const data: unknown = JSON.parse(storage.getItem(storageKey) ?? "null");
        if (Array.isArray(data)) {
            return { collapsed: new Set(data.filter((id): id is string => typeof id === "string" && validID(id))) };
        }
    } catch {
        // Preferences can be unavailable or malformed.
    }
    return { collapsed: new Set() };
}

export function saveViewState(storage: PreferenceStorage, state: ViewState) {
    try {
        if (state.collapsed.size) storage.setItem(storageKey, JSON.stringify([...state.collapsed]));
        else storage.removeItem(storageKey);
    } catch {
        // Keep the in-memory state when the preference cannot be written.
    }
}
