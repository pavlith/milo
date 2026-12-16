export interface SidebarState {
    selected?: string;
    expanded: string[];
    scrollTop: number;
}

function object(raw?: string): Record<string, unknown> {
    try {
        const value: unknown = JSON.parse(raw ?? "null");
        if (value && typeof value === "object" && !Array.isArray(value)) return value as Record<string, unknown>;
    } catch { /* Older hosts and new surfaces start with defaults. */ }
    return {};
}

function scroll(value: unknown): number {
    return typeof value === "number" && Number.isFinite(value) ? Math.max(0, value) : 0;
}

/** Accept both the common contract and the legacy Contacts/Drive presentation state. */
export function readSidebarState(raw?: string, defaults: Partial<SidebarState> = {}, legacyExpanded: readonly string[] = []): SidebarState {
    const value = object(raw);
    const selected = typeof value.selected === "string" ? value.selected
        : typeof value.section === "string" ? value.section : defaults.selected;
    const expanded = Array.isArray(value.expanded)
        ? [...value.expanded.filter((id): id is string => typeof id === "string" && !!id), ...(!Object.hasOwn(value, "scrollTop") ? legacyExpanded : [])]
        : value.expanded === false ? [] : defaults.expanded ?? [];
    return {
        selected,
        expanded: [...new Set(expanded)],
        scrollTop: scroll(value.scrollTop ?? value.scroll ?? defaults.scrollTop),
    };
}

/** Persist bounded, JSON-safe UI state, without storing resource data. */
export function sidebarStateJSON(state: { selected?: string; expanded: Iterable<string>; scrollTop: number }, limit = 64): string {
    return JSON.stringify({
        selected: state.selected,
        expanded: [...new Set(state.expanded)].slice(-Math.max(1, limit)),
        scrollTop: scroll(state.scrollTop),
    });
}
