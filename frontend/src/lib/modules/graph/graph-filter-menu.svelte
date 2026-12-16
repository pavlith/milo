<script lang="ts">
    import { FilterPopover } from "@milo-platform/view/filters";
    import { Button } from "@milo-platform/ui/button";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { t } from "$lib/i18n";
    import { defaultGraphFilters, graphFilterCount, toggleGraphFilter, type FilterGroup, type FilterOptions, type GraphFilters } from "./graph-filters";

    let { filters, options, disabled = false, global = false, onChange }: {
        filters: GraphFilters; options: FilterOptions; disabled?: boolean; global?: boolean;
        onChange: (filters: GraphFilters) => void;
    } = $props();
    const groups = [
        { id: "providers", title: "knowledge.filterProviders" },
        { id: "types", title: "knowledge.filterTypes" },
        { id: "relations", title: "knowledge.filterRelations" },
    ] as const satisfies readonly { id: FilterGroup; title: string }[];
    const flags = [
        { id: "hideUnavailable", title: "knowledge.filterUnavailable" },
        { id: "hideIsolated", title: "knowledge.filterIsolated" },
        { id: "highlightSelected", title: "knowledge.filterHighlight" },
    ] as const;
    let count = $derived(graphFilterCount(filters));
</script>

<FilterPopover label={$t("knowledge.graphFilters")} {count}>
    <div class="filter-menu">
        <div class="heading">
            <strong>{$t("knowledge.graphFilters")}</strong>
            <Button size="sm" variant="ghost" disabled={disabled || !count} onclick={() => onChange(defaultGraphFilters())}>{$t("knowledge.filterReset")}</Button>
        </div>
        <p class="hint">{$t(global ? "knowledge.globalFilterScope" : "knowledge.filterScope")}</p>
        {#each groups as group (group.id)}
            <fieldset disabled={disabled}>
                <legend>{$t(group.title)}</legend>
                {#if !options[group.id].length}<p class="hint">{$t("knowledge.filterEmpty")}</p>{/if}
                {#each options[group.id] as option (option.id)}
                    <label class="choice">
                        <Checkbox checked={!filters[group.id].includes(option.id)} onchange={() => onChange(toggleGraphFilter(filters, group.id, option.id))} />
                        <span class="name">{option.label}</span><small>{option.count}</small>
                    </label>
                {/each}
            </fieldset>
        {/each}
        <fieldset disabled={disabled}>
            <legend>{$t("knowledge.filterVisibility")}</legend>
            {#each flags as flag (flag.id)}
                <label class="choice">
                    <Checkbox checked={filters[flag.id]} onchange={() => onChange({ ...filters, [flag.id]: !filters[flag.id] })} />
                    <span class="name">{$t(flag.title)}</span>
                </label>
            {/each}
        </fieldset>
    </div>
</FilterPopover>

<style>
    .filter-menu, fieldset { display: grid; min-width: 0; gap: var(--milo-space-2); }
    .heading, .choice { display: flex; align-items: center; gap: var(--milo-space-2); }
    .heading { justify-content: space-between; }
    fieldset { border-top: 1px solid var(--border); padding-top: var(--milo-space-2); }
    legend { font-weight: 600; }
    .name { flex: 1; min-width: 0; overflow-wrap: anywhere; }
    small, .hint { color: var(--muted-foreground); font-size: var(--milo-text-caption); }
</style>
