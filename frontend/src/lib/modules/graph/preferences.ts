import { readonly, writable, get } from "svelte/store";
import type { PreferenceStorage } from "$lib/platform/types";
import type { GraphDirection } from "./graph-data";

export interface GraphPreferences {
    depth: number;
    direction: GraphDirection;
    includeRelated: boolean;
    hideUnavailable: boolean;
    hideIsolated: boolean;
    highlightSelected: boolean;
}

export const graphPreferencesKey = "milo.graph.preferences";
export const defaultGraphPreferences = (): GraphPreferences => ({
    depth: 2, direction: "both", includeRelated: false,
    hideUnavailable: false, hideIsolated: false, highlightSelected: false,
});

export function normalizeGraphPreferences(value: unknown): GraphPreferences {
    const defaults = defaultGraphPreferences();
    if (!value || typeof value !== "object") return defaults;
    const candidate = value as Partial<GraphPreferences>;
    return {
        depth: typeof candidate.depth === "number" && Number.isInteger(candidate.depth) && candidate.depth >= 1 && candidate.depth <= 4 ? candidate.depth : defaults.depth,
        direction: candidate.direction === "incoming" || candidate.direction === "outgoing" || candidate.direction === "both" ? candidate.direction : defaults.direction,
        includeRelated: candidate.includeRelated === true,
        hideUnavailable: candidate.hideUnavailable === true,
        hideIsolated: candidate.hideIsolated === true,
        highlightSelected: candidate.highlightSelected === true,
    };
}

export function createGraphPreferences(storage: PreferenceStorage) {
    let initial = defaultGraphPreferences();
    try { initial = normalizeGraphPreferences(JSON.parse(storage.getItem(graphPreferencesKey) || "null")); } catch { /* Invalid persisted data. */ }
    const state = writable(initial);
    return {
        state: readonly(state),
        update(patch: Partial<GraphPreferences>) {
            const next = normalizeGraphPreferences({ ...get(state), ...patch });
            try { storage.setItem(graphPreferencesKey, JSON.stringify(next)); } catch { return false; }
            state.set(next);
            return true;
        },
        reset() {
            try { storage.removeItem(graphPreferencesKey); } catch { return false; }
            state.set(defaultGraphPreferences());
            return true;
        },
    };
}

const current = writable(defaultGraphPreferences());
export const graphPreferences = readonly(current);
let controller: ReturnType<typeof createGraphPreferences> | undefined;
let unsubscribe: (() => void) | undefined;

export function configureGraphPreferences(storage: PreferenceStorage) {
    unsubscribe?.();
    controller = createGraphPreferences(storage);
    unsubscribe = controller.state.subscribe(value => current.set(value));
}
export function updateGraphPreferences(patch: Partial<GraphPreferences>) {
    return controller?.update(patch) ?? false;
}
export function resetGraphPreferences() {
    return controller?.reset() ?? false;
}
