import type { PreferenceStorage } from '../../runtime/model/platform.ts';
import type { Activity } from '../../runtime/contributions.ts';
import { validID } from '../../runtime/actions/registry.ts';

export const activityStorageKey = 'milo.workbench.activity';
export const panelStorageKey = 'milo.workbench.panel';
export type ContributionSelection = Pick<Activity, 'id' | 'owner'>;

export function loadContributionSelection(
    key: string,
    storage: Pick<PreferenceStorage, 'getItem'>
): ContributionSelection | undefined {
    try {
        const value = JSON.parse(storage.getItem(key) ?? 'null');
        if (
            typeof value?.id === 'string' &&
            typeof value?.owner === 'string' &&
            validID(value.id) &&
            validID(value.owner) &&
            value.id.startsWith(value.owner + '.')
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
    storage: Pick<PreferenceStorage, 'setItem' | 'removeItem'>
) {
    try {
        if (selection)
            storage.setItem(key, JSON.stringify({ id: selection.id, owner: selection.owner }));
        else storage.removeItem(key);
    } catch {
        // Keep the current selection even when storage is unavailable.
    }
}

export function selectedActivity(
    activities: readonly Activity[],
    selection: ContributionSelection | undefined
) {
    if (!selection) return undefined;
    return activities.find(
        ({ id, owner, action, secondaryView }) =>
            !action && !secondaryView && id === selection.id && owner === selection.owner
    );
}

export function selectedPanel<T extends { id: string; owner?: string }>(
    panels: readonly T[],
    selection: { id: string; owner?: string } | undefined
) {
    if (!selection) return panels[0];
    return panels.find(({ id, owner }) => id === selection.id && owner === selection.owner) ?? panels[0];
}

export function activityClickOpens(selected: boolean, visible: boolean) {
    return !selected || !visible;
}
