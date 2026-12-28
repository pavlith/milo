export interface SidebarState {
    selected?: string;
    expanded: string[];
    scrollTop: number;
    pages?: Record<string, number>;
    trayHeight?: number;
}

function object(raw?: string): Record<string, unknown> {
    try {
        if (raw && raw.length > 2048) return {};
        const value: unknown = JSON.parse(raw ?? "null");
        if (value && typeof value === "object" && !Array.isArray(value)) return value as Record<string, unknown>;
    } catch {
        /* Older hosts and new surfaces start with defaults. */
    }
    return {};
}

function scroll(value: unknown): number {
    return typeof value === "number" && Number.isFinite(value) ? Math.max(0, value) : 0;
}

/** Accept both the common contract and the legacy Contacts/Drive presentation state. */
export function readSidebarState(
    raw?: string,
    defaults: Partial<SidebarState> = {},
    legacyExpanded: readonly string[] = []
): SidebarState {
    const value = object(raw);
    const selected =
        typeof value.selected === "string"
            ? value.selected
            : typeof value.section === "string"
              ? value.section
              : defaults.selected;
    const expanded = Array.isArray(value.expanded)
        ? [
              ...value.expanded.filter((id): id is string => typeof id === "string" && !!id),
              ...(!Object.hasOwn(value, "scrollTop") ? legacyExpanded : []),
          ]
        : value.expanded === false
          ? []
          : (defaults.expanded ?? []);
    return {
        ...(typeof value.trayHeight === "number" && Number.isFinite(value.trayHeight) ? {trayHeight: Math.min(480,Math.max(96,value.trayHeight))}: {}),
        ...(Object.hasOwn(value, "pages")
            ? {
                  pages: Object.fromEntries(
                      Object.entries(value.pages && typeof value.pages === "object" ? value.pages : {})
                          .filter(
                              ([key, n]) =>
                                  key.length <= 128 && Number.isSafeInteger(n) && Number(n) > 0 && Number(n) <= 768
                          )
                          .slice(0, 12)
                  ) as Record<string, number>,
              }
            : {}),
        selected: selected?.slice(0, 256),
        expanded: [...new Set(expanded)].filter((id) => id.length <= 128).slice(-40),
        scrollTop: scroll(value.scrollTop ?? value.scroll ?? defaults.scrollTop),
    };
}

/** Persist bounded, JSON-safe UI state, without storing resource data. */
export function sidebarStateJSON(
    state: { selected?: string; expanded: Iterable<string>; scrollTop: number; pages?: Record<string, number>; trayHeight?: number },
    limit = 40
): string {
    const expanded = [...new Set(state.expanded)]
        .filter((id) => typeof id === "string" && id.length <= 128)
        .slice(-Math.max(1, Math.min(40, limit)));
    const pages = Object.fromEntries(
        Object.entries(state.pages ?? {})
            .filter(([id, n]) => id.length <= 128 && Number.isSafeInteger(n) && n > 0 && n <= 768)
            .slice(-12)
    );
    const value = {
        selected: state.selected?.slice(0, 256),
        expanded,
        scrollTop: scroll(state.scrollTop),
        ...(state.pages ? { pages } : {}),
        ...(typeof state.trayHeight === "number" && Number.isFinite(state.trayHeight) ? {trayHeight:Math.min(480,Math.max(96,state.trayHeight))}:{}),
    };
    while (JSON.stringify(value).length > 2048 && value.expanded.length) value.expanded.shift();
    while (JSON.stringify(value).length > 2048 && Object.keys(value.pages ?? {}).length)
        delete value.pages![Object.keys(value.pages ?? {})[0]];
    return JSON.stringify(value);
}

/** Ignore scroll events until the initial navigation content has been rendered. */
export function createSidebarScroll(initialScrollTop: number) {
    let restored = false;
    return {
        restore(element: Pick<HTMLElement, "scrollTop"> | null) {
            if (!element || restored) return;
            element.scrollTop = scroll(initialScrollTop);
            restored = true;
        },
        capture(element: Pick<HTMLElement, "scrollTop">): number | undefined {
            return restored ? scroll(element.scrollTop) : undefined;
        },
    };
}

type SidebarNavigation = Omit<Parameters<typeof sidebarStateJSON>[0], "scrollTop">;

/** Persist caller-owned selection and expansion, with one restored scroll position. */
export function createSidebarPresentation(
    initial: string | undefined,
    write: (value: string) => void,
    defaults?: Partial<SidebarState>,
    legacyExpanded?: readonly string[]
) {
    const saved = readSidebarState(initial, defaults, legacyExpanded);
    const scroll = createSidebarScroll(saved.scrollTop);
    let scrollTop = saved.scrollTop;
    let navigation: SidebarNavigation | undefined;
    let previous = initial;
    function persist(force = false) {
        if (!navigation) return;
        const value = sidebarStateJSON({ ...navigation, scrollTop });
        if (force || value !== previous) {
            write(value);
            previous = value;
        }
    }
    return {
        saved,
        /** Publish the latest presentation before disposal; false if not initialized. */
        flush(element?: Pick<HTMLElement, "scrollTop"> | null): boolean {
            if (!navigation) return false;
            if (element) {
                const position = scroll.capture(element);
                if (position !== undefined) scrollTop = position;
            }
            persist(true);
            return true;
        },
        restore: scroll.restore,
        capture(element: Pick<HTMLElement, "scrollTop">) {
            const position = scroll.capture(element);
            if (position === undefined || position === scrollTop) return;
            scrollTop = position;
            persist();
        },
        save(state: SidebarNavigation) {
            navigation = state;
            persist();
        },
    };
}

/** Bind host refresh and same-owner data invalidation to the same loader. */
export function subscribeSidebarRefresh(
    sources: {
        onRefresh?: (listener: () => Promise<void>) => () => void;
        onDataChanged?: (listener: () => void) => () => void;
        onVisibleDataChanged?: (listener: () => void) => () => void;
    },
    refresh: () => void | Promise<void>
) {
    const run = async () => { await refresh(); };
    const stopRefresh = sources.onRefresh?.(run);
    const stopDataChanged = (sources.onVisibleDataChanged ?? sources.onDataChanged)?.(run);
    return () => {
        stopRefresh?.();
        stopDataChanged?.();
    };
}
