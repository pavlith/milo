import { nativeExtensions } from "$lib/platform/extensions";
import { SvelteSet } from "svelte/reactivity";
import { get, readable, writable, type Readable } from "svelte/store";
import type { Activation, Package } from "../../../../bindings/github.com/pavlith/milo/modules/extensions/models";
import { withSignal } from "../backend-catalog";
import { runGuarded } from "../operation-guard";
import { createExtensionRefreshScope, extensionPollInterval, extensionRefresh } from "./catalog";

export interface Installed {
    token: string;
    dispose: () => Promise<boolean>;
}

export function connectExtensionSessions(
    apply: (lease: Activation) => Installed,
    open: Readable<boolean>,
    {
        visible = readable(true),
        mountAfterCommit = false,
    }: {
        visible?: Readable<boolean>;
        mountAfterCommit?: boolean;
    } = {}
) {
    const api = nativeExtensions.connect;
    const entries = writable<readonly Package[] | undefined>(undefined);
    const listError = writable("");
    const active = new Map<string, Installed>();
    const busy = new SvelteSet<string>();
    const lifetime = new AbortController();

    let catalogKey: string | undefined;
    let liveCatalog = false;
    let poll: ReturnType<typeof setTimeout> | undefined;
    let pollDelay = 0;

    const catalog = createExtensionRefreshScope((signal) => {
        const refreshCatalog = extensionRefresh(
            async () => {
                const server = await api();
                return { server, packages: (await withSignal(signal, server.List)) ?? [] };
            },
            async ({ server, packages }, current) => {
                listError.set("");
                const key = JSON.stringify(packages);
                if (catalogKey !== key) {
                    catalogKey = key;
                    entries.set(packages);
                }
                liveCatalog = packages.some(({ state }) => state === "active" || state === "activating");
                const live = new Set(packages.filter(({ state }) => state === "active").map(({ id }) => id));
                for (const [id, session] of active) {
                    if (!current()) return;
                    if (live.has(id)) continue;
                    await runGuarded(busy, [id], async () => {
                        if (await session.dispose()) active.delete(id);
                    });
                }
                for (const id of live) {
                    if (!current()) return;
                    if (active.has(id)) continue;
                    await runGuarded(busy, [id], async () => {
                        const activation = await withSignal(signal, () => server.Active(id)).catch(
                            () => undefined
                        );
                        if (!activation || !current()) return;
                        try {
                            active.set(id, apply(activation));
                        } catch (error) {
                            await server.Reject(id, activation.session, String(error));
                            // The backend event schedules reconciliation on rollback.
                            throw error;
                        }
                    });
                }
            },
            (error) => listError.set(String(error)),
            signal
        );
        return {
            refresh: refreshCatalog,
            dispose: nativeExtensions.onChanged(() => void refresh(true)),
        };
    }, lifetime.signal);

    function schedulePoll() {
        if (lifetime.signal.aborted || !get(visible)) {
            clearTimeout(poll);
            poll = undefined;
            return;
        }
        const delay = extensionPollInterval(get(open), liveCatalog || active.size > 0, !!get(listError));
        if (poll !== undefined && pollDelay === delay) return;
        clearTimeout(poll);
        poll = undefined;
        if (!delay) return;
        pollDelay = delay;
        poll = setTimeout(() => {
            poll = undefined;
            void refresh();
        }, delay);
    }

    async function refresh(invalidate = false) {
        if (!get(visible)) return;
        await catalog.refresh(invalidate);
        schedulePoll();
    }

    const currentState = (id: string) => get(entries)?.find((item) => item.id === id)?.state;

    async function operate(key: string, run: () => Promise<void>) {
        if (lifetime.signal.aborted || busy.has(key)) return;
        try {
            await runGuarded(busy, [key], async () => {
                try {
                    await run();
                } finally {
                    await refresh(true);
                }
            });
        } finally {
            // Reconcile changes that arrived while this owner was locked.
            if ((currentState(key) === "active") !== active.has(key)) void refresh();
        }
    }

    async function release(id: string) {
        const session = active.get(id);
        if (!session) return true;
        if (!(await session.dispose())) return false;
        active.delete(id);
        return true;
    }

    function activate(id: string) {
        return operate(id, async () => {
            const state = currentState(id);
            if (state !== "disabled" && state !== "failed") return;
            const server = await api();
            if (!(await release(id))) return;
            let lease: Activation | undefined;
            let installed: Installed | undefined;
            try {
                lease = await server.Prepare(id);
                lifetime.signal.throwIfAborted();
                if (!mountAfterCommit) installed = apply(lease);
                await server.Commit(id, lease.session);
                lifetime.signal.throwIfAborted();
                active.set(id, installed ?? apply(lease));
            } catch (error) {
                try {
                    if (installed) await installed.dispose();
                } finally {
                    if (lease) {
                        if (lifetime.signal.aborted) await server.Deactivate(id, lease.session);
                        else await server.Reject(id, lease.session, String(error));
                    }
                }
                throw error;
            }
        });
    }

    function deactivate(id: string) {
        return operate(id, async () => {
            if (currentState(id) !== "active") return;
            const token = active.get(id)?.token;
            if (!(await release(id))) return;
            const server = await api();
            await server.Deactivate(id, token ?? (await server.Active(id)).session);
        });
    }

    const offOpen = open.subscribe(schedulePoll);
    const offVisibility = visible.subscribe((shown) => {
        catalog.setVisible(shown);
        if (shown) void refresh(true);
        else schedulePoll();
    });
    return {
        entries,
        listError,
        busy,
        activate,
        deactivate,
        operate,
        release,
        currentState,
        refresh,
        signal: lifetime.signal,
        dispose() {
            lifetime.abort();
            offVisibility();
            offOpen();
            clearTimeout(poll);
        },
    };
}
