import type { CancellablePromise } from "@wailsio/runtime";
import { readable } from "svelte/store";
import { whileMobileVisible } from "../platform/mobile/lifecycle.ts";
import type { MobileLifecycle } from "../platform/types.ts";
import { withSignal } from "./backend-catalog.ts";
import { connectProjection, type ProjectionState, type ReconcileInterval } from "./projection.ts";

export function backendStore<T extends { revision: number }, D extends { revision: number }>(
    connect: (signal: AbortSignal) => Promise<{
        load: () => PromiseLike<T>;
        listen: (receive: (delta: D) => void) => () => void;
    }>,
    apply: (current: T, delta: D) => T,
    applied?: (delta: D) => void,
    reconcileEveryMS: ReconcileInterval<T> = 0,
    presentation?: MobileLifecycle
) {
    return readable<ProjectionState<T>>({ status: "loading" }, (update) => {
        update({ status: "loading" });
        return whileMobileVisible(presentation, () => {
            const lifetime = new AbortController();
            let disconnect: (() => void) | undefined;
            void connect(lifetime.signal)
                .then(({ load, listen }) => {
                    if (!lifetime.signal.aborted)
                        disconnect = connectProjection(load, listen, apply, update, applied, reconcileEveryMS);
                })
                .catch((error: unknown) => {
                    if (!lifetime.signal.aborted) update({ status: "error", error: String(error) });
                });
            return () => {
                lifetime.abort();
                disconnect?.();
            };
        });
    });
}

export function projectService<T extends { revision: number }, D extends { revision: number }>(
    service: {
        connect: () => Promise<{ List: () => CancellablePromise<T> }>;
        onChanged: (receive: (delta: D) => void) => () => void;
    },
    apply: (current: T, delta: D) => T,
    applied?: (delta: D) => void,
    reconcileEveryMS: ReconcileInterval<T> = 0,
    presentation?: MobileLifecycle
) {
    return backendStore(
        async (signal) => {
            const api = await service.connect();
            return { load: () => withSignal(signal, api.List), listen: service.onChanged };
        },
        apply,
        applied,
        reconcileEveryMS,
        presentation
    );
}
