import type { PreferenceStorage } from "../../runtime/model/platform.ts";
import type { Activity, View } from "../../runtime/contributions.ts";
import { validID } from "../../runtime/actions/registry.ts";
import { paneDefaults, type ResizableRegion } from "../../runtime/state.ts";

export const activityStorageKey = "milo.workbench.activity";
export const panelStorageKey = "milo.workbench.panel";
export type ContributionSelection = Pick<Activity, "id" | "owner">;

export function loadContributionSelection(
    key: string,
    storage: Pick<PreferenceStorage, "getItem">
): ContributionSelection | undefined {
    try {
        const value = JSON.parse(storage.getItem(key) ?? "null");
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

export function saveContributionSelection(
    key: string,
    selection: ContributionSelection | undefined,
    storage: Pick<PreferenceStorage, "setItem" | "removeItem">
) {
    try {
        if (selection) storage.setItem(key, JSON.stringify({ id: selection.id, owner: selection.owner }));
        else storage.removeItem(key);
    } catch {
        // Keep the current selection even when storage is unavailable.
    }
}

export function selectedActivity(activities: readonly Activity[], selection: ContributionSelection | undefined) {
    if (!selection) return undefined;
    return activities.find(({ id, owner, action }) => !action && id === selection.id && owner === selection.owner);
}

export function selectedPanel<T extends ContributionSelection>(
    panels: readonly T[],
    selection: ContributionSelection | undefined
) {
    if (!selection) return panels[0];
    return panels.find(({ id, owner }) => id === selection.id && owner === selection.owner) ?? panels[0];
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

export function panelPresentation(pane: Pick<Pane, "isExpanded"> | undefined, focused: boolean, maximized: boolean) {
    if (!paneVisible(pane, focused)) return "hidden";
    return maximized ? "maximized" : "normal";
}

export function resetPane(pane: Pane, region: ResizableRegion) {
    pane.resize(paneDefaults[region].size);
    if (region !== "primary") pane.collapse();
}
