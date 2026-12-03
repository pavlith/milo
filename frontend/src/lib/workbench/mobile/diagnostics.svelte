<script lang="ts">
    import { Button } from "$lib/components/ui/button";
    import { onDestroy, onMount, untrack } from "svelte";
    import { createWorkbenchRuntime } from "$lib/workbench/shared/runtime";
    import { createEditorNavigation } from "$lib/workbench/shared/navigation";
    import { registerWorkbenchSearch } from "$lib/workbench/shared/search";
    import { actionIDs, workbenchOwner } from "$lib/modules/action/ids";
    import type { Result, SearchGroup } from "$lib/modules/search/registry";
    import { activeTab } from "$lib/editors/model";

    import type { AndroidPlatform, RuntimeInfo } from "$lib/platform/types";

    const props: { platform: AndroidPlatform } = $props();
    const platform = untrack(() => props.platform);
    const { diagnostics, theme } = platform;
    let info = $state<RuntimeInfo>();
    let connection = $state("Not tested");
    let eventStatus = $state("Not tested");
    let connectionError = $state("");
    let eventError = $state("");
    let testing = $state(false);
    let waiting = $state(false);
    let actionError = $state("");
    const owner = "milo.mobile.diagnostics";
    const actionIds = { probe: owner + ".probe", event: owner + ".event", theme: owner + ".theme" };
    const detailsId = owner + ".runtime-details";
    const { actions, searches, contributions, registry, manager, lifetime, createSearchSession } = createWorkbenchRuntime({
        context: () => ({ layer: "workbench", flags: ["workbench"] }),
        report: (failure, id) => { if (!lifetime.signal.aborted) actionError = id + ": " + failure; },
    });

    lifetime.add(platform.dispose);
    onDestroy(() => { void lifetime.dispose(); });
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

    async function probe(signal: AbortSignal) {
        if (testing) return;
        testing = true;
        connection = "Testing";
        connectionError = "";
        info = undefined;
        try {
            const result = await diagnostics.probe(signal);
            if (signal.aborted) return;
            info = result;
            connection = "Connected";
        } catch (error) {
            if (!signal.aborted) {
                connection = "Failed";
                connectionError = String(error);
            }
        } finally {
            if (!lifetime.signal.aborted) testing = false;
        }
    }

    async function testEvent(signal: AbortSignal) {
        if (waiting) return;
        waiting = true;
        eventStatus = "Waiting";
        eventError = "";
        try {
            await diagnostics.testEvent(signal);
            if (!signal.aborted) eventStatus = "Received";
        } catch (error) {
            if (!signal.aborted) {
                eventStatus = "Failed";
                eventError = String(error);
            }
        } finally {
            if (!lifetime.signal.aborted) waiting = false;
        }
    }

    function toggleTheme() {
        theme.setMode($theme === "dark" ? "light" : "dark");
    }

    onMount(() => {
        contributions.activate(owner, (add) => {
            add("action", { id: actionIds.probe, title: "Test Go connection", delegates: [workbenchOwner] }, { enabled: () => !testing, run: (_args, signal) => probe(signal) });
            add("action", { id: actionIds.event, title: "Test Go event", delegates: [workbenchOwner] }, { enabled: () => !waiting, run: (_args, signal) => testEvent(signal) });
            add("action", { id: actionIds.theme, title: "Switch theme", delegates: [workbenchOwner] }, { run: toggleTheme });
            add("editor", { id: detailsId, title: "Runtime details", kind: "singleton", preview: false },
                { load: () => import("./runtime-details.svelte") });
        });
        contributions.activate(workbenchOwner, navigation.register);
        registerWorkbenchSearch(contributions, () => actions.list(), () => registry.listChoices(), () => manager.state, () => translate);
        lifetime.add(manager.subscribe((state) => workspace = state));
        void invoke(actionIds.probe);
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
            <p class="text-base text-muted-foreground">Android runtime diagnostics</p>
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
            <Button class="h-12 text-base" variant="outline" onclick={() => void invoke(actionIds.theme)}>Switch to {$theme === "dark" ? "light" : "dark"} theme</Button>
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
