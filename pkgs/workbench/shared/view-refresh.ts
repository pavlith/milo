import { writable, type Readable } from "svelte/store";

// Owned by a single view contribution and activation. Only the currently
// connected frame can receive the host's refresh request.
export interface ViewRefresh {
    enabled: Readable<boolean>;
    run: () => void;
}

export function createViewRefresh() {
    const enabled = writable(false);
    let current: (() => void) | undefined;
    const refresh: ViewRefresh = {
        enabled,
        run: () => current?.(),
    };
    return {
        refresh,
        attach(handler: () => void) {
            const attached = () => handler();
            current = attached;
            enabled.set(true);
            return () => {
                if (current !== attached) return;
                current = undefined;
                enabled.set(false);
            };
        },
    };
}
