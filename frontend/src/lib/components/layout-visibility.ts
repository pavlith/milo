import type { Activity, View } from "../contributions.ts";
import { validID } from "../modules/action/registry.ts";
import { paneDefaults, type ResizableRegion } from "../state.ts";

export const activityStorageKey = "milo.workbench.activity";
export type ActivitySelection = Pick<Activity, "id" | "owner">;

export function loadActivitySelection(storage?: Pick<Storage, "getItem">): ActivitySelection | undefined {
    try {
        const value = JSON.parse((storage ?? localStorage).getItem(activityStorageKey) ?? "null");
        if (
            typeof value?.id === "string" &&
            typeof value?.owner === "string" &&
            validID(value.id) &&
            validID(value.owner) &&
            value.id.startsWith(value.owner + ".")
        ) {
            return { id: value.id, owner: value.owner };
        }
    } catch {
        // Use the default selection when storage is unavailable or malformed.
    }
}

export function saveActivitySelection(
    selection?: ActivitySelection,
    storage?: Pick<Storage, "setItem" | "removeItem">
) {
    try {
        const target = storage ?? localStorage;
        if (selection) target.setItem(activityStorageKey, JSON.stringify(selection));
        else target.removeItem(activityStorageKey);
    } catch {
        // Keep the current selection even when storage is unavailable.
    }
}

export function selectedActivity(activities: readonly Activity[], selection: ActivitySelection | undefined) {
    return activities.find(({ id, owner, action }) => !action && id === selection?.id && owner === selection.owner);
}

export function hasActivityViews(views: readonly View[], activity: string) {
    return views.some((view) => view.activity === activity);
}

export function activityClickOpens(selected: boolean, visible: boolean, hasViews: boolean) {
    return hasViews && (!selected || !visible);
}

type Pane = { isExpanded: () => boolean; resize: (size: number) => void; collapse: () => void };

export function paneVisible(pane: Pick<Pane, "isExpanded"> | undefined, focused: boolean, hasContent = true) {
    return !focused && hasContent && (pane?.isExpanded() ?? false);
}

export function resetPane(pane: Pane, region: ResizableRegion) {
    pane.resize(paneDefaults[region].size);
    if (region !== "primary") pane.collapse();
}
