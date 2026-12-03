<script lang="ts">
    import SearchIcon from "@lucide/svelte/icons/search";
    import { untrack } from "svelte";
    import * as InputGroup from "$lib/components/ui/input-group";
    import { t } from "$lib/i18n";
    import ListItem from "../components/list-item.svelte";
    import Section from "../components/section.svelte";
    import State from "../components/state.svelte";
    import { getMobileContext } from "../context";
    import { mobileSearchTranslation } from "../search";

    const {
        runtime: { searches, actions },
        search: { query, groups, run, invoke },
        diagnostics,
        choices,
    } = getMobileContext();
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
        const input = $query;
        const providers = $searches;
        return untrack(() => run(input, providers));
    });
</script>

<div class="grid gap-4">
    <InputGroup.Root class="min-h-(--mobile-touch)">
        <InputGroup.Addon><SearchIcon class="size-5" aria-hidden="true" /></InputGroup.Addon>
        <InputGroup.Input
            type="search"
            class="mobile-search-input min-h-(--mobile-touch) text-(length:--mobile-input)"
            bind:value={$query}
            maxlength={256}
            autocomplete="off"
            enterkeyhint="search"
            aria-label={$t("workbench.search")}
            placeholder={$t("workbench.search.placeholder")}
        />
    </InputGroup.Root>

    {#if hasInput}
        {#each $groups as group (group.provider.id)}
            {@const label = labels(group.provider.label)}
            {#if group.results.length}
                <Section title={label}>
                    {#each group.results as result (result.id)}
                        <ListItem
                            title={result.title}
                            description={result.description}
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
