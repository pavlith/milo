<script lang="ts">
    import { untrack } from "svelte";
    import { t } from "$lib/i18n";
    import { useSystemState } from "$lib/modules/system-state";
    import SearchField from "@milo-platform/workbench/mobile/components/search-field.svelte";
    import ListItem from "@milo-platform/workbench/mobile/components/list-item.svelte";
    import Section from "@milo-platform/workbench/mobile/components/section.svelte";
    import State from "@milo-platform/workbench/mobile/components/state.svelte";
    import { getMobileContext } from "../context";
    import { mobileSearchTranslation } from "@milo-platform/workbench/mobile/search";

    const {
        runtime: { searches, actions },
        search: { query, groups, run, invoke },
        diagnostics,
        visible,
        choices,
    } = getMobileContext();
    const { settings } = useSystemState();
    const labels = $derived(mobileSearchTranslation($t));
    const hasInput = $derived(!!$query.trim());
    const pending = $derived($groups.some((group) => group.pending));
    const hasResults = $derived($groups.some((group) => group.results.length));
    const failed = $derived($groups.some((group) => group.error));

    $effect(() => {
        // Refresh matches after catalog, locale or diagnostic availability changes.
        $t;
        $actions;
        $diagnostics;
        $choices;
        $settings;
        const input = $query;
        const providers = $searches;
        if ($visible) return untrack(() => run(input, providers));
    });
</script>

<div class="grid gap-4">
    <SearchField bind:value={$query} label={$t("workbench.search")} placeholder={$t("workbench.search.placeholder")} />

    {#if hasInput}
        {#each $groups as group (group.provider.id)}
            {@const label = labels(group.provider.label)}
            {#if group.results.length}
                <Section title={label}>
                    {#each group.results as result (result.id)}
                        <ListItem
                            title={$t({ en: result.title, ru: result.titleRU })}
                            description={result.description && $t({ en: result.description, ru: result.descriptionRU })}
                            icon={result.icon}
                            navigates={!!result.resource || group.provider.scope === "editors"}
                            disabled={!result.action || actions.status(result.action, result.owner) !== "enabled"}
                            onclick={() => void invoke(result)}
                        />
                    {/each}
                </Section>
            {/if}
            {#if group.error}
                <State state="error" message={$t("workbench.search." + group.error, label)} />
            {/if}
        {/each}
        {#if pending}
            <State state="loading" message={$t("mobile.search.loading")} />
        {:else if !hasResults && !failed}
            <State state="empty" message={$t("workbench.search.empty")} />
        {/if}
    {:else}
        <p class="text-muted-foreground">{$t("mobile.search.prompt")}</p>
    {/if}
</div>
