<script lang="ts">
    import { Call, Events } from "@wailsio/runtime";
    import { Button } from "$lib/components/ui/button";
    import { onMount } from "svelte";
    import { createWorkbenchRuntime } from "$lib/workbench/shared/runtime";
    import { createEditorNavigation } from "$lib/workbench/shared/navigation";
    import { registerWorkbenchSearch } from "$lib/workbench/shared/search";
    import { actionIDs, workbenchOwner } from "$lib/modules/action/ids";
    import type { Result, SearchGroup } from "$lib/modules/search/registry";
    import { activeTab } from "$lib/editors/model";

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
    const detailsId = owner + ".runtime-details";
    const { actions, searches, contributions, registry, manager, lifetime, createSearchSession } = createWorkbenchRuntime({
        context: () => ({ layer: "workbench", flags: ["workbench"] }),
        report: (failure, id) => { if (!lifetime.signal.aborted) actionError = id + ": " + failure; },
    });

    let query = $state("");
    let groups = $state.raw<readonly SearchGroup[]>([]);
    let workspace = $state.raw(manager.state);
    let active = $derived(activeTab(workspace.groups.find((group) => group.id === workspace.focusedGroupId)));
    const navigation = createEditorNavigation(manager, () => workspace);
    const search = createSearchSession((update) => groups = update);
    const translate = (key: string) => ({
        "workbench.search.actions": "Actions",
        "workbench.search.editors": "Resources",
        "workbench.search.openTab": "Open resource",
        "workbench.search.openEditor": "Open resource",
    } as Record<string, string>)[key] ?? key;

    $effect(() => {
        if (query.trim() && !active) search.query(query, $searches);
        else { search.cancel(); groups = []; }
        return search.cancel;
    });

    async function selectResult(result: Result) {
        if (!result.action) return;
        if (await actions.invoke(result.action, result.owner) && !lifetime.signal.aborted) query = "";
    }

    async function closeDetails() {
        if (active) await manager.close(active.groupId, "self", active.id);
    }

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
            add("action", { id: actionIds.probe, title: "Test Go connection", delegates: [workbenchOwner] }, { enabled: () => !testing, run: probe });
            add("action", { id: actionIds.event, title: "Test Go event", delegates: [workbenchOwner] }, { enabled: () => !waiting, run: testEvent });
            add("action", { id: actionIds.theme, title: "Switch theme", delegates: [workbenchOwner] }, { run: toggleTheme });
            add("editor", { id: detailsId, title: "Runtime details", kind: "singleton", preview: false },
                { load: () => import("./runtime-details.svelte") });
        });
        contributions.activate(workbenchOwner, navigation.register);
        registerWorkbenchSearch(contributions, () => actions.list(), () => registry.listChoices(), () => manager.state, () => translate);
        lifetime.add(manager.subscribe((state) => workspace = state));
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
            <p class="text-base text-muted-foreground">M02.3 · Shared search and navigation</p>
        </section>
        {#if active}
            {@const registration = registry.get(active.editorTypeId)}
            <Button class="h-12 text-base" variant="outline" onclick={closeDetails}>Back to diagnostics</Button>
            {#if registration}
                {#await registry.resolveRenderer(registration)}
                    <p role="status">Loading resource…</p>
                {:then Renderer}
                    <Renderer tab={active} context={manager.context(active.id)} />
                {:catch}
                    <p role="alert">Resource is unavailable.</p>
                {/await}
            {/if}
        {:else}
        <section class="space-y-2" aria-label="Search diagnostics">
            <label for="mobile-search" class="text-sm font-medium">Search actions and resources</label>
            <input id="mobile-search" type="search" bind:value={query} maxlength={256}
                placeholder="Search Milo" class="h-12 w-full rounded-md border bg-background px-3 text-base" />
            {#if query.trim()}
                {#each groups as group (group.provider.id)}
                    {#if group.results.length}
                        <p class="text-xs text-muted-foreground">{translate(group.provider.label)}</p>
                        {#each group.results as result (result.id)}
                            <Button class="h-auto min-h-12 w-full justify-start whitespace-normal text-start" variant="outline"
                                disabled={!result.action || actions.status(result.action, result.owner) !== "enabled"}
                                onclick={() => void selectResult(result)}>{result.title}</Button>
                        {/each}
                    {/if}
                    {#if group.error}<p role="status" class="text-sm text-destructive">Search unavailable</p>{/if}
                {/each}
                {#if groups.some((group) => group.pending)}
                    <p role="status" class="text-sm text-muted-foreground">Searching…</p>
                {:else if !groups.some((group) => group.results.length)}
                    <p role="status" class="text-sm text-muted-foreground">No results</p>
                {/if}
            {/if}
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
            <Button class="h-12 text-base" variant="outline" onclick={() => void actions.invoke({ id: actionIDs.openEditor, args: { choice: detailsId } }, workbenchOwner)}>Runtime details</Button>
        </div>
        {/if}
        <p class="text-sm text-muted-foreground">Desktop extensions and system modules are not started by this experimental host.</p>
    </div>
</main>

<style>
    .mobile-root {
        padding: max(1rem, env(safe-area-inset-top, 0px)) max(1rem, env(safe-area-inset-right, 0px))
            max(1rem, env(safe-area-inset-bottom, 0px)) max(1rem, env(safe-area-inset-left, 0px));
    }
</style>
