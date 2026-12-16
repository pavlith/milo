<script lang="ts">
    import { SettingsGroup, SettingsChoice, SettingsToggle } from "@milo-platform/ui/settings";
    import { Button } from "@milo-platform/ui/button";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import type { SettingsPageProps } from "@milo-platform/workbench/contributions";
    import { t } from "$lib/i18n";
    import { graphPreferences, updateGraphPreferences, resetGraphPreferences, type GraphPreferences } from "./preferences";
    let { section }: SettingsPageProps = $props();
    let failed = $state(false);
    const depths = [1, 2, 3, 4].map(depth => ({ value: String(depth), label: String(depth) }));
    const directions = $derived([
        { value: "both" as const, label: $t("knowledge.graphBoth") },
        { value: "incoming" as const, label: $t("knowledge.incoming") },
        { value: "outgoing" as const, label: $t("knowledge.outgoing") },
    ]);
    function change(patch: Partial<GraphPreferences>) { failed = !updateGraphPreferences(patch); }
</script>

<div class="grid min-w-0 gap-4">
    <SettingsGroup title={$t("graph.defaults")} description={$t("graph.defaultsDescription")} focusOnMount={section === "defaults"}>
        <SettingsChoice label={$t("knowledge.graphDepth")} value={String($graphPreferences.depth)} options={depths}
            change={value => change({ depth: Number(value) })} />
        <SettingsChoice label={$t("knowledge.graphDirection")} value={$graphPreferences.direction} options={directions}
            change={direction => change({ direction })} />
        <SettingsToggle label={$t("knowledge.includeRelated")} description={$t("knowledge.graphSearchScope")}
            checked={$graphPreferences.includeRelated} change={includeRelated => change({ includeRelated })} />
    </SettingsGroup>
    <SettingsGroup title={$t("knowledge.filterVisibility")} focusOnMount={section === "visibility"}>
        <SettingsToggle label={$t("knowledge.filterUnavailable")} checked={$graphPreferences.hideUnavailable}
            change={hideUnavailable => change({ hideUnavailable })} />
        <SettingsToggle label={$t("knowledge.filterIsolated")} checked={$graphPreferences.hideIsolated}
            change={hideIsolated => change({ hideIsolated })} />
        <SettingsToggle label={$t("knowledge.filterHighlight")} checked={$graphPreferences.highlightSelected}
            change={highlightSelected => change({ highlightSelected })} />
    </SettingsGroup>
    <SettingsGroup title={$t("graph.data")} description={$t("graph.dataDescription")}>
        <Button size="sm" variant="outline" class="w-fit" onclick={() => { failed = !resetGraphPreferences(); }}>
            {$t("graph.reset")}
        </Button>
        {#if failed}<InlineStatus tone="error" message={$t("settings.saveError")} />{/if}
    </SettingsGroup>
</div>
