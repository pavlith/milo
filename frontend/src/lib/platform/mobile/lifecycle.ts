import { get, writable } from "svelte/store";
import type { MobileLifecycle } from "../types.ts";

type Visibility = Pick<Document, "visibilityState" | "addEventListener" | "removeEventListener">;

export function createMobileLifecycle(
    document: Visibility,
    listenActivity: (receive: (resumed: boolean) => void) => () => void,
    signal: AbortSignal
): MobileLifecycle {
    // Startup can miss ActivityResumed; until a native event arrives, use
    // the document state. Once paused, a visible WebView alone is insufficient.
    let activityResumed = true;
    const visible = writable(document.visibilityState === "visible");
    const resume = new Set<() => void>();
    function visibility() {
        if (!signal.aborted) visible.set(activityResumed && document.visibilityState === "visible");
    }
    if (signal.aborted) {
        visible.set(false);
        return { visible, onResume: () => () => {} };
    }
    document.addEventListener("visibilitychange", visibility);
    const off = listenActivity((resumed) => {
        const wasVisible = get(visible);
        activityResumed = resumed;
        visibility();
        if (resumed && wasVisible && get(visible)) {
            for (const receive of resume) receive();
        }
    });
    signal.addEventListener(
        "abort",
        () => {
            document.removeEventListener("visibilitychange", visibility);
            off();
            visible.set(false);
            resume.clear();
        },
        { once: true }
    );

    return {
        visible,
        onResume(receive) {
            if (signal.aborted) return () => {};
            resume.add(receive);
            return () => {
                resume.delete(receive);
            };
        },
    };
}

export function whileMobileVisible(lifecycle: MobileLifecycle | undefined, connect: () => () => void) {
    if (!lifecycle) return connect();
    let release: (() => void) | undefined;
    const stopVisibility = lifecycle.visible.subscribe((visible) => {
        release?.();
        release = visible ? connect() : undefined;
    });
    const stopResume = lifecycle.onResume(() => {
        if (!release) return;
        release();
        release = connect();
    });
    return () => {
        stopVisibility();
        stopResume();
        release?.();
    };
}
