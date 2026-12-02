<script lang="ts" generics="Props extends Record<string, unknown>">
    import type { ContributionComponent } from "$lib/contributions";
    import { t } from "$lib/i18n";

    let { entry, props }: { entry: ContributionComponent<Props>; props: Props } = $props();
    let loading = $derived(entry.load);
    let pending = $derived(loading && Promise.resolve().then(loading));
</script>

{#if entry.component}
    <entry.component {...props} />
{:else if pending}
    {#await pending}
        <p class="text-muted-foreground px-3 py-2 text-xs" role="status">{$t("system.loading")}</p>
    {:then { default: Content }}
        <Content {...props} />
    {:catch}
        <p class="text-destructive px-3 py-2 text-xs" role="alert">{$t("workbench.contribution.unavailable")}</p>
    {/await}
{/if}
