<script module lang="ts">
    // Weak keys allow removed contributions to be collected; failed loads remain retryable.
    const loaded = new WeakMap<object, unknown>();
    const loadingModules = new WeakMap<object, Promise<unknown>>();
</script>

<script lang="ts" generics="Props extends Record<string, unknown>">
    import type { ContributionComponent } from "@pavlith/ide/runtime/contributions";
    import { useWorkbenchPresentation } from "@pavlith/ide/presentation/context";
    const { translate: t } = useWorkbenchPresentation();
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { Button } from "@milo-platform/ui/button";

    let { entry, props }: { entry: ContributionComponent<Props>; props: Props } = $props();
    let loading = $derived(entry.load);
    let attempt = $state(0);
    let cached = $derived(loading ? loaded.get(loading) as Awaited<ReturnType<NonNullable<typeof loading>>> | undefined : undefined);
    let pending = $derived.by(() => {
        void attempt;
        const load = loading;
        if (!load || cached) return undefined;
        const current = loadingModules.get(load);
        if (current) return current as ReturnType<typeof load>;
        const request = Promise.resolve().then(load).then((module) => {
            loaded.set(load, module);
            return module;
        }).finally(() => loadingModules.delete(load));
        loadingModules.set(load, request);
        return request;
    });
</script>

{#if entry.component}
    <entry.component {...props} />
{:else if cached}
    <cached.default {...props} />
{:else if pending}
    {#await pending}
        <LoadingState class="px-3 py-2 text-xs" message={$t("system.loading")} />
    {:then { default: Content }}
        <Content {...props} />
    {:catch}
        <ErrorState class="px-3 py-2 text-xs" message={$t("workbench.contribution.unavailable")}>
            {#snippet retry()}<Button size="xs" variant="outline" onclick={() => attempt++}>{$t("workbench.view.retry")}</Button>{/snippet}
        </ErrorState>
    {/await}
{/if}
