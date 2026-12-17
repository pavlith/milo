import { onMount } from "svelte";
import type { MailClient, Operation, Status } from "./client";

export function observeStatus(client: MailClient, changed?: () => void) {
    let current = $state.raw<Status>();
    let unavailable = $state(false);
    let pending = $state<Operation | "cancel">();
    let rejected = $state<Operation | "cancel">();
    let lastStarted = $state<string>();
    let refresh = () => Promise.resolve();

    onMount(() => {
        let alive = true;
        let visible = true;
        let timer: ReturnType<typeof setTimeout>;
        let inFlight: Promise<void> | undefined;
        function poll() {
            clearTimeout(timer);
            if (!alive || !visible || document.hidden) return Promise.resolve();
            return (inFlight ??= (async () => {
                try {
                    const status = await client.status();
                    if (!alive) return;
                    const invalidated = current?.revision !== status.revision;
                    if (JSON.stringify(current) !== JSON.stringify(status)) current = status;
                    unavailable = false;
                    if (invalidated) changed?.();
                } catch {
                    if (alive) unavailable = true;
                } finally {
                    inFlight = undefined;
                    if (alive && visible && !document.hidden)
                        timer = setTimeout(poll, current?.state === "running" ? 600 : 2300);
                }
            })());
        }
        refresh = async () => {
            if (inFlight) await inFlight;
            await poll();
        };
        const unsubscribe = client.subscribeVisible?.((value) => {
            visible = value;
            void poll();
        });
        void poll();
        document.addEventListener("visibilitychange", poll);
        return () => {
            alive = false;
            clearTimeout(timer);
            unsubscribe?.();
            document.removeEventListener("visibilitychange", poll);
            refresh = () => Promise.resolve();
        };
    });

    async function run(kind: Operation | "cancel", work: () => Promise<string | void>) {
        if (pending || (kind !== "cancel" && current?.state === "running")) return false;
        if (kind !== "cancel") lastStarted = undefined;
        pending = kind;
        rejected = undefined;
        try {
            const id = await work();
            if (id) lastStarted = id;
            await refresh();
            return true;
        } catch {
            rejected = kind;
            return false;
        } finally {
            pending = undefined;
        }
    }

    return {
        get lastStarted() {
            return lastStarted;
        },
        get current() {
            return current;
        },
        get unavailable() {
            return unavailable;
        },
        get pending() {
            return pending;
        },
        get rejected() {
            return rejected;
        },
        get busy() {
            return !!pending || current?.state === "running";
        },
        start: (kind: Operation, args: Record<string, string>) => run(kind, () => client.start(kind, args)),
        cancel: () =>
            current && (current.kind === "sync" || current.kind === "hydrate" || current.kind === "attachment" || current.kind === "oauth") && current.id
                ? run("cancel", () => client.cancel(current!.id!))
                : Promise.resolve(false),
        refresh: () => refresh(),
    };
}
