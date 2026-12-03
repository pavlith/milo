import { writable, type Readable } from "svelte/store";
import type { MobileDestination } from "../../contributions.ts";
import type { EditorManager } from "../../editors/manager.ts";
import type { AndroidPlatform } from "../../platform/types.ts";
import type { WorkbenchRuntime } from "../shared/runtime.ts";

type Destination = Pick<MobileDestination, "id" | "placement">;

export type MobileRoute = { kind: "screen" | "resource"; id: string; section?: string };

export function createMobileNavigation(
    manager: EditorManager,
    destinations: Readable<readonly Destination[]>,
    homeId: string,
    lifetime: WorkbenchRuntime["lifetime"],
    nativeBack: AndroidPlatform["navigation"]["nativeBack"],
    dismissOverlay: () => boolean
) {
    const home: MobileRoute = { kind: "screen", id: homeId };
    let stack = [home];
    const current = () => stack[stack.length - 1];
    const { subscribe, set } = writable({ current: home, canGoBack: false });
    let screens: readonly Destination[] = [];

    function update(next: MobileRoute[]) {
        stack = next;
        set({ current: current(), canGoBack: stack.length > 1 });
    }

    function push(route: MobileRoute) {
        const match = (entry: MobileRoute) => entry.kind === route.kind && entry.id === route.id;
        if (!match(current()) || current().section !== route.section)
            update([...stack.filter((entry) => !match(entry)), route]);
    }

    function selectPrimary(id: string) {
        const route = current();
        if (
            lifetime.signal.aborted ||
            route.kind !== "screen" ||
            !screens.some((screen) => screen.id === route.id && screen.placement === "primary") ||
            !screens.some((screen) => screen.id === id && screen.placement === "primary") ||
            route.id === id
        )
            return;
        update(id === homeId ? [home] : [home, { kind: "screen", id }]);
    }

    function openScreen(id: string, section?: string) {
        if (!lifetime.signal.aborted && screens.some((screen) => screen.id === id)) {
            push(section ? { kind: "screen", id, section } : { kind: "screen", id });
        }
    }

    function showActiveResource() {
        const id = manager.focusedGroup.activeId;
        if (id && !lifetime.signal.aborted) push({ kind: "resource", id });
    }

    function restore(next: MobileRoute[]) {
        update(next);
        const route = current();
        if (route.kind === "resource" && route.id !== manager.focusedGroup.activeId) {
            // Complete the current workspace notification before synchronizing focus.
            queueMicrotask(() => {
                if (!lifetime.signal.aborted && current() === route) manager.focusTab(route.id);
            });
        }
    }

    async function back(): Promise<boolean> {
        if (lifetime.signal.aborted) return false;
        if (dismissOverlay()) return true;
        if (stack.length === 1) return false;
        const route = current();
        if (route.kind === "resource") {
            const group = manager.state.groups.find(({ tabs }) => tabs.some(({ id }) => id === route.id));
            return group ? manager.close(group.id, "self", route.id) : false;
        }
        restore(stack.slice(0, -1));
        return true;
    }

    lifetime.add(
        destinations.subscribe((entries) => {
            screens = entries;
            const live = stack.filter(
                (route) => route.kind === "resource" || route.id === homeId || entries.some(({ id }) => id === route.id)
            );
            if (live.length !== stack.length) restore(live);
        })
    );
    let previousActive = manager.focusedGroup.activeId;
    let previousIds = new Set(manager.state.groups.flatMap(({ tabs }) => tabs.map(({ id }) => id)));
    lifetime.add(
        manager.subscribe((workspace) => {
            const active = manager.focusedGroup.activeId;
            const liveIds = new Set(workspace.groups.flatMap(({ tabs }) => tabs.map(({ id }) => id)));
            // A close can focus a remaining editor internally. The mobile stack owns the return destination.
            const opened =
                active &&
                active !== previousActive &&
                (!previousActive || liveIds.has(previousActive) || !previousIds.has(active));
            previousActive = active;
            previousIds = liveIds;
            const live = stack.filter((route) => route.kind === "screen" || liveIds.has(route.id));
            if (live.length !== stack.length) restore(live);
            if (opened) showActiveResource();
        })
    );
    if (nativeBack) lifetime.add(nativeBack.subscribe(() => void back()));

    return { subscribe, selectPrimary, openScreen, showActiveResource, back };
}
