<script lang="ts" generics="Props extends Record<string, unknown>">
    import type { ContributionComponent } from "@milo-platform/workbench/contributions";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();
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
        <p class="text-muted-foreground px-3 py-2 text-xs" role="status">{$t("system.loading")}</p>
    {:then { default: Content }}
        <Content {...props} />
    {:catch}
        <div class="grid justify-items-start gap-2 px-3 py-2 text-xs">
            <p class="text-destructive" role="alert">{$t("workbench.contribution.unavailable")}</p>
            <Button size="xs" variant="outline" onclick={() => attempt++}>{$t("workbench.view.retry")}</Button>
        </div>
    {/await}
{/if}
