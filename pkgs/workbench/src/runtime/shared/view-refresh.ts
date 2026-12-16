import { writable, type Readable } from "svelte/store";

type Refresh = () => void | Promise<void>;

// Only the currently connected renderer can receive this view's refresh.
export interface ViewRefresh {
    enabled: Readable<boolean>;
    busy: Readable<boolean>;
    run: () => void;
}

export function createViewRefresh() {
    const enabled = writable(false);
    const busy = writable(false);
    let current: { handler: Refresh; running: boolean } | undefined;
    const refresh: ViewRefresh = {
        enabled,
        busy,
        run() {
            const attached = current;
            if (!attached || attached.running) return;
            attached.running = true;
            busy.set(true);
            const finish = () => {
                attached.running = false;
                if (current === attached) busy.set(false);
            };
            try {
                const pending = attached.handler();
                if (pending) void pending.then(finish, finish);
                else finish();
            } catch {
                finish();
            }
        },
    };
    return {
        refresh,
        attach(handler: Refresh) {
            const attached = { handler, running: false };
            current = attached;
            busy.set(false);
            enabled.set(true);
            return () => {
                if (current !== attached) return;
                current = undefined;
                enabled.set(false);
                busy.set(false);
            };
        },
    };
}
