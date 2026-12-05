<script lang="ts" generics="Props extends Record<string, unknown>">
    import type { ContributionComponent } from "@milo-platform/workbench/contributions";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { Button } from "@milo-platform/ui/button";

    let { entry, props }: { entry: ContributionComponent<Props>; props: Props } = $props();
    let loading = $derived(entry.load);
    let attempt = $state(0);
    let pending = $derived.by(() => {
        void attempt;
        return loading && Promise.resolve().then(loading);
    });
</script>

{#if entry.component}
    <entry.component {...props} />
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
