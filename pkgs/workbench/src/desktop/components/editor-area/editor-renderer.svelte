<script lang="ts">
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { Button } from "@milo-platform/ui/button";
    import type { EditorManager } from "@milo-platform/workbench/editors/manager";
    import type { EditorTab } from "@milo-platform/workbench/editors/model";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();

    let { tab, manager, onclose }: { tab: EditorTab; manager: EditorManager; onclose: () => void } = $props();
    let attempt = $state(0);
    let registryRevision = $state(0);
    let tabId = $derived(tab.id);
    let typeId = $derived(tab.editorTypeId);
    let ownerId = $derived(tab.ownerId);

    $effect(() => manager.registry.subscribe(() => registryRevision++));
    let registration = $derived.by(() => {
        registryRevision;
        const entry = manager.registry.get(typeId);
        return entry?.ownerId === ownerId ? entry : undefined;
    });

    let renderer = $derived.by(() => {
        attempt;
        const entry = registration;
        if (!entry) return;
        return manager.registry.resolveRenderer(entry);
    });
</script>

{#snippet unavailable(retry: boolean)}
    {#snippet closeAction()}<Button variant="ghost" size="sm" onclick={onclose}>{$t("pane.header.menu.close.self")}</Button>{/snippet}
    {#if retry}
        <ErrorState class="p-4 text-sm" message={$t("workbench.view.unavailable")} secondary={closeAction}>
            {#snippet retry()}<Button variant="outline" size="sm" onclick={() => attempt++}>{$t("workbench.view.retry")}</Button>{/snippet}
        </ErrorState>
    {:else}
        <EmptyState class="text-muted-foreground p-4 text-sm" role="status" message={$t("workbench.view.unavailable")} action={closeAction} />
    {/if}
{/snippet}

{#if renderer}
    {#key attempt}
        {#await renderer}
            <LoadingState class="p-4 text-sm" message={$t("pane.loading")} />
        {:then Renderer}
            <svelte:boundary>
                <Renderer {tab} context={manager.context(tabId)} />
                {#snippet failed()}
                    {@render unavailable(true)}
                {/snippet}
            </svelte:boundary>
        {:catch}
            {@render unavailable(true)}
        {/await}
    {/key}
{:else}
    {@render unavailable(false)}
{/if}
