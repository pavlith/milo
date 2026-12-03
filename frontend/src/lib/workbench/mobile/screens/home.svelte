<script lang="ts">
    import Activity from "@lucide/svelte/icons/activity";
    import FileText from "@lucide/svelte/icons/file-text";
    import { t } from "$lib/i18n";
    import ListItem from "../components/list-item.svelte";
    import Section from "../components/section.svelte";
    import State from "../components/state.svelte";
    import { getMobileContext } from "../context";

    const { choices, diagnostics, openResource } = getMobileContext();
    const status = $derived($diagnostics.connection.status);
</script>

<section class="mobile-panel overflow-hidden" aria-labelledby="mobile-home-heading">
    <div class="grid gap-1 px-4 py-5">
        <h2 id="mobile-home-heading" class="text-(length:--mobile-heading) leading-tight font-semibold">
            {$t("mobile.workbench")}
        </h2>
    </div>
    <div class="flex items-center gap-3 border-t px-4 py-3" role="status">
        <Activity class="text-primary size-5 shrink-0" aria-hidden="true" />
        <span class="min-w-0 flex-1 font-medium">{$t("mobile.diagnostics.runtime")}</span>
        <span class="text-muted-foreground text-end text-xs" data-runtime-status={status}>
            {$t("mobile.runtime." + status)}
        </span>
    </div>
</section>

{#if $choices.length}
    <Section title={$t("mobile.resources")}>
        {#each $choices as choice (choice.id)}
            <ListItem
                title={$t(choice.title)}
                icon={choice.icon ?? FileText}
                navigates
                onclick={() => void openResource(choice.id)}
            />
        {/each}
    </Section>
{:else}
    <State state="empty" message={$t("mobile.resources.empty")} />
{/if}
