<script lang="ts">
    import { Call, Events } from "@wailsio/runtime";
    import { Button } from "$lib/components/ui/button";
    import { onMount } from "svelte";
    import { createWorkbenchRuntime } from "$lib/workbench/shared/runtime";

    type Info = {
        version: string;
        os: string;
        arch: string;
        storageOK: boolean;
        storageError?: string;
    };

    const service = "github.com/pavlith/milo/mobile.Service";
    const eventName = "milo:mobile-probe";
    let info = $state<Info>();
    let connection = $state("Not tested");
    let eventStatus = $state("Not tested");
    let connectionError = $state("");
    let eventError = $state("");
    let testing = $state(false);
    let waiting = $state(false);
    let dark = $state(false);
    let pending = "";
    let sequence = 0;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let actionError = $state("");
    const owner = "milo.mobile.diagnostics";
    const actionIds = { probe: owner + ".probe", event: owner + ".event", theme: owner + ".theme" };
    const { actions, contributions, lifetime } = createWorkbenchRuntime({
        context: () => ({ layer: "workbench", flags: ["workbench"] }),
        report: (failure, id) => { if (!lifetime.signal.aborted) actionError = id + ": " + failure; },
    });

    function invoke(id: string) {
        actionError = "";
        return actions.invoke({ id }, owner);
    }

    function withTimeout<T>(promise: PromiseLike<T>): Promise<T> {
        return new Promise((resolve, reject) => {
            const timeout = setTimeout(() => reject(new Error("Go response timed out")), 8000);
            Promise.resolve(promise).then(
                (value) => { clearTimeout(timeout); resolve(value); },
                (error: unknown) => { clearTimeout(timeout); reject(error); }
            );
        });
    }

    async function probe() {
        if (testing) return;
        testing = true;
        connection = "Testing";
        connectionError = "";
        info = undefined;
        try {
            const response: unknown = await withTimeout(Call.ByName(service + ".Probe"));
            if (lifetime.signal.aborted) return;
            if (typeof response !== "object" || response === null) throw new Error("Invalid Go response");
            const result = response as Partial<Info>;
            if (result.os !== "android" || typeof result.version !== "string" ||
                typeof result.arch !== "string" || typeof result.storageOK !== "boolean") {
                throw new Error("Unexpected native runtime response");
            }
            info = result as Info;
            connection = "Connected";
        } catch (error) {
            if (!lifetime.signal.aborted) {
                connection = "Failed";
                connectionError = String(error);
            }
        } finally {
            if (!lifetime.signal.aborted) testing = false;
        }
    }

    function finishEvent(status: string, error = "") {
        clearTimeout(timer);
        timer = undefined;
        pending = "";
        waiting = false;
        eventStatus = status;
        eventError = error;
    }

    async function testEvent() {
        if (waiting) return;
        const nonce = Date.now().toString(36) + "-" + (++sequence).toString(36);
        pending = nonce;
        waiting = true;
        eventStatus = "Waiting";
        eventError = "";
        timer = setTimeout(() => {
            if (pending === nonce) finishEvent("Failed", "No matching Go event received");
        }, 8000);
        try {
            await withTimeout(Call.ByName(service + ".EmitProbe", nonce));
        } catch (error) {
            if (!lifetime.signal.aborted && pending === nonce) finishEvent("Failed", String(error));
        }
    }

    function toggleTheme() {
        dark = !dark;
        document.documentElement.classList.toggle("dark", dark);
    }

    onMount(() => {
        dark = window.matchMedia("(prefers-color-scheme: dark)").matches;
        document.documentElement.classList.toggle("dark", dark);
        const off = Events.On(eventName, ({ data }) => {
            if (!lifetime.signal.aborted && pending && data === pending) finishEvent("Received");
        });
        lifetime.add(off);
        lifetime.add(() => clearTimeout(timer));
        contributions.activate(owner, (add) => {
            add("action", { id: actionIds.probe, title: "Test Go connection" }, { enabled: () => !testing, run: probe });
            add("action", { id: actionIds.event, title: "Test Go event" }, { enabled: () => !waiting, run: testEvent });
            add("action", { id: actionIds.theme, title: "Switch theme" }, { run: toggleTheme });
        });
        void invoke(actionIds.probe);
        return () => { void lifetime.dispose(); };
    });
</script>

<main class="mobile-root h-full w-full overflow-y-auto bg-background text-foreground">
    <div class="mx-auto flex min-h-full w-full max-w-md flex-col gap-6">
        <header class="flex items-center gap-3 border-b pb-4">
            <span class="text-3xl font-semibold" aria-hidden="true">m</span>
            <span class="text-lg font-medium">Milo</span>
        </header>
        <section class="space-y-2">
            <h1 class="text-3xl font-semibold tracking-tight">Mobile Foundation</h1>
            <p class="text-base text-muted-foreground">M02.2 · Shared runtime lifecycle</p>
        </section>
        <dl class="space-y-4 rounded-lg border bg-muted p-4 text-base" aria-live="polite">
            <div class="flex justify-between gap-4"><dt>Version</dt><dd>{info?.version ?? "—"}</dd></div>
            <div class="flex justify-between gap-4"><dt>Platform</dt><dd>{info?.os ?? "—"}</dd></div>
            <div class="flex justify-between gap-4"><dt>Architecture</dt><dd>{info?.arch ?? "—"}</dd></div>
            <div class="flex justify-between gap-4"><dt>Go runtime</dt><dd>{connection}</dd></div>
            <div class="flex justify-between gap-4"><dt>Private storage</dt><dd>{info ? (info.storageOK ? "Verified" : "Failed") : "Not tested"}</dd></div>
            <div class="flex justify-between gap-4"><dt>Go events</dt><dd>{eventStatus}</dd></div>
            {#if connectionError || info?.storageError || eventError || actionError}
                <div class="break-words text-sm text-destructive" role="alert">
                    {#if connectionError}<p>{connectionError}</p>{/if}
                    {#if info?.storageError}<p>{info.storageError}</p>{/if}
                    {#if eventError}<p>{eventError}</p>{/if}
                    {#if actionError}<p>{actionError}</p>{/if}
                </div>
            {/if}
        </dl>
        <div class="flex flex-col gap-3">
            <Button class="h-12 text-base" onclick={() => void invoke(actionIds.probe)} disabled={testing}>Test Go connection</Button>
            <Button class="h-12 text-base" variant="outline" onclick={() => void invoke(actionIds.event)} disabled={waiting}>Test Go event</Button>
            <Button class="h-12 text-base" variant="outline" onclick={() => void invoke(actionIds.theme)}>Switch to {dark ? "light" : "dark"} theme</Button>
        </div>
        <p class="text-sm text-muted-foreground">Desktop extensions and system modules are not started by this experimental host.</p>
    </div>
</main>

<style>
    .mobile-root {
        padding: max(1rem, env(safe-area-inset-top, 0px)) max(1rem, env(safe-area-inset-right, 0px))
            max(1rem, env(safe-area-inset-bottom, 0px)) max(1rem, env(safe-area-inset-left, 0px));
    }
</style>
