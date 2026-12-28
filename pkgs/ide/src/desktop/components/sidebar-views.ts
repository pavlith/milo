import { validID, type ActionContext } from "../../runtime/actions/registry.ts";
import type { EditorTab } from "../../runtime/editors/model.ts";
import type { Activity, ViewDescriptor } from "../../runtime/contributions.ts";
import type { PreferenceStorage } from "../../runtime/model/platform.ts";

export type SidebarLocation = "primary" | "secondary";

export interface ViewState {
    collapsed: ReadonlySet<string>;
    order: readonly string[];
    secondary: ReadonlySet<string>;
    secondaryTarget?: string;
}

const storageKey = "milo.workbench.viewLayout";
const legacyCollapseKey = "milo.workbench.collapsedViews";

export function defaultViewState(): ViewState {
    return { collapsed: new Set(), order: [], secondary: new Set() };
}

function viewIDs(value: unknown): string[] {
    if (!Array.isArray(value)) return [];
    return [...new Set(value.slice(0, 2048).filter((id): id is string => typeof id === "string" && validID(id)))];
}

export function loadViewState(storage: PreferenceStorage): ViewState {
    try {
        const saved = storage.getItem(storageKey);
        if (saved === null) {
            const collapsed: unknown = JSON.parse(storage.getItem(legacyCollapseKey) ?? "null");
            return { ...defaultViewState(), collapsed: new Set(viewIDs(collapsed)) };
        }
        const data: unknown = JSON.parse(saved);
        if (data && typeof data === "object" && "version" in data && data.version === 1) {
            return {
                collapsed: new Set(viewIDs("collapsed" in data ? data.collapsed : undefined)),
                order: viewIDs("order" in data ? data.order : undefined),
                secondary: new Set(viewIDs("secondary" in data ? data.secondary : undefined)),
                secondaryTarget: "secondaryTarget" in data && typeof data.secondaryTarget === "string" &&
                    validID(data.secondaryTarget) ? data.secondaryTarget : undefined,
            };
        }
    } catch {
        // Preferences can be unavailable or malformed.
    }
    return defaultViewState();
}

export function saveViewState(storage: PreferenceStorage, state: ViewState) {
    try {
        storage.removeItem(legacyCollapseKey);
        if (state.collapsed.size || state.order.length || state.secondary.size || state.secondaryTarget) {
            storage.setItem(storageKey, JSON.stringify({
                version: 1,
                collapsed: [...state.collapsed],
                order: state.order,
                secondary: [...state.secondary],
                secondaryTarget: state.secondaryTarget,
            }));
        } else {
            storage.removeItem(storageKey);
        }
    } catch {
        // Keep the in-memory state when the preference cannot be written.
    }
}

export function sidebarLayout(
    views: readonly ViewDescriptor[],
    activities: readonly Activity[],
    state: ViewState,
    actionContext: ActionContext,
    activeTab?: EditorTab
) {
    const owners = new Map(activities.filter(({ action }) => !action).map(({ id, owner }) => [id, owner]));
    const primary = new Map<string, ViewDescriptor[]>();
    const secondary: ViewDescriptor[] = [];
    const moves = new Map<string, SidebarLocation>();
    const order = new Map(state.order.map((id, index) => [id, index]));
    const rank = (view: ViewDescriptor) => view.kind === "custom" ? order.get(view.id) ?? order.size : order.size;
    const ordered = views.toSorted((a, b) => rank(a) - rank(b));
    for (const view of ordered) {
        if (view.region === "overlay" || (view.activity && !owners.has(view.activity))) continue;
        const movable = view.region === "primary" && view.movable && owners.get(view.activity) === view.owner;
        const location = movable && state.secondary.has(view.id) ? "secondary" : view.region ?? "primary";
        if (view.when?.({ location, activity: view.activity, actionContext, activeTab }) === false) continue;
        if (movable) {
            const target = location === "primary" ? "secondary" : "primary";
            if (view.when?.({ location: target, activity: view.activity, actionContext, activeTab }) !== false) {
                moves.set(view.id, target);
            }
        }
        if (location === "secondary") secondary.push(view);
        else if (view.activity) {
            const entries = primary.get(view.activity) ?? [];
            entries.push(view);
            primary.set(view.activity, entries);
        }
    }
    return { primary, secondary, moves };
}

/** Preserve DOM order across activity reorder, collapse and registry updates. */
export function visitedActivities(
    previous: ReadonlySet<string>,
    activities: readonly Activity[],
    active?: Activity
): ReadonlySet<string> {
    const registered = new Set(activities.map(entry => entry.id));
    const next = new Set([...previous].filter(id => registered.has(id)));
    if (active && registered.has(active.id)) next.add(active.id);
    return next.size === previous.size && [...next].every(id => previous.has(id)) ? previous : next;
}

export function retainedActivities(visited: ReadonlySet<string>, activities: readonly Activity[]) {
    const byId = new Map(activities.map(entry => [entry.id, entry]));
    return [...visited].flatMap(id => {
        const entry = byId.get(id);
        return entry ? [entry] : [];
    });
}

export function retainedSecondaryViews(registered: readonly ViewDescriptor[], available: readonly ViewDescriptor[]) {
    return [
        ...available,
        ...registered.filter(view => view.kind === 'custom' && view.region === 'secondary' &&
            !available.includes(view)),
    ];
}

export function activitySecondaryView(activity: Activity, views: readonly ViewDescriptor[]) {
    if (!activity.secondaryView) return undefined;
    return views.find(({ id, owner }) => id === activity.secondaryView && owner === activity.owner);
}

export function secondaryPresentation(
    activities: readonly Activity[], views: readonly ViewDescriptor[], state: ViewState
) {
    const linked = new Set(activities.flatMap(activity => {
        const view = activitySecondaryView(activity, views);
        return view ? [view.id] : [];
    }));
    const regular = views.filter(view => !linked.has(view.id));
    const target = views.find(view => view.id === state.secondaryTarget) ?? views.find(view => linked.has(view.id));
    const standalone = target && linked.has(target.id) ? target : undefined;
    return { standalone, visible: standalone ? [standalone] : regular };
}

export function selectSecondaryView(state: ViewState, id: string): ViewState {
    const collapsed = new Set(state.collapsed);
    collapsed.delete(id);
    return { ...state, collapsed, secondaryTarget: id };
}

export function toggleViewState(state: ViewState, id: string): ViewState {
    const collapsed = new Set(state.collapsed);
    if (!collapsed.delete(id)) collapsed.add(id);
    return { ...state, collapsed };
}

export function moveSidebarView(state: ViewState, id: string, target: SidebarLocation): ViewState {
    const secondary = new Set(state.secondary);
    if (target === "secondary") secondary.add(id);
    else secondary.delete(id);
    return { ...state, secondary };
}

export function reorderSidebarView(
    state: ViewState, views: readonly ViewDescriptor[], id: string, direction: -1 | 1
): ViewState {
    const peers = views.filter(({ kind }) => kind !== "navigation").map(({ id }) => id);
    const index = peers.indexOf(id);
    const neighbor = peers[index + direction];
    if (index < 0 || !neighbor) return state;

    const order = [...new Set([...state.order, ...peers])];
    const current = order.indexOf(id);
    const adjacent = order.indexOf(neighbor);
    order[current] = neighbor;
    order[adjacent] = id;
    return { ...state, order };
}

export const sidebarViewMenuSelector = (id: string) => `[data-view-layout-id="${CSS.escape(id)}"]`;
