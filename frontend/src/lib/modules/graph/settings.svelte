<script lang="ts">
    import { untrack } from "svelte";
    import { createForm } from "@milo-platform/ui/form-field";
    import { SettingsContent, SettingsGroup, SettingsChoice, SettingsToggle } from "@milo-platform/ui/settings";
    import { Button } from "@milo-platform/ui/button";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import type { SettingsPageProps } from "@pavlith/ide/runtime/contributions";
    import { t } from "$lib/i18n";
    import { graphPreferences, updateGraphPreferences, resetGraphPreferences, type GraphPreferences } from "./preferences";
    import { graphSections } from "./settings-fields";

    let { section, group: fallback }: SettingsPageProps = $props();
    const fields = [...graphSections[0].fields, ...graphSections[1].fields];
    const directions = ["both", "incoming", "outgoing"] as const;
    function draft() {
        return createForm<GraphPreferences>(fields, $graphPreferences, "immediate", patch => {
            if (!updateGraphPreferences(patch)) throw Error("Graph preferences write failed");
        });
    }
    let form = $state(untrack(draft));
    let failure = $state<string>();
    async function change<K extends keyof GraphPreferences>(id: K, value: GraphPreferences[K]) {
        failure = undefined;
        if (!await form.change(id, value)) {
            form.reset();
            failure = id;
        }
    }
    function reset() {
        if (!resetGraphPreferences()) { failure = "data"; return; }
        form = draft();
        failure = undefined;
    }
</script>

<SettingsContent focus={section} fallback={fallback}>
    {#each graphSections as group (group.id)}
        <SettingsGroup fieldID={group.id} title={$t(group.title)}
            description={"description" in group ? $t(group.description) : undefined}>
            {#if group.id === "data"}
                <Button size="sm" variant="outline" class="w-fit" disabled={form.saving} onclick={reset}>{$t("graph.reset")}</Button>
                {#if failure === group.id}<InlineStatus tone="error" message={$t("settings.saveError")} />{/if}
            {:else}
                {#each group.fields as field (field.id)}
                    {@const label = $t(field.title)}
                    {@const fieldID = field.id}
                    {#if field.id === "depth"}
                        <SettingsChoice {fieldID} {label} value={String($graphPreferences.depth)} disabled={form.saving}
                            options={field.options.map(value => ({ value, label: value }))}
                            change={value => void change("depth", Number(value))} />
                    {:else if field.id === "direction"}
                        <SettingsChoice {fieldID} {label} value={$graphPreferences.direction} disabled={form.saving}
                            options={directions.map((value, i) => ({ value, label: $t(field.options[i]) }))}
                            change={value => void change("direction", value)} />
                    {:else}
                        <SettingsToggle {fieldID} {label} checked={$graphPreferences[field.id]} disabled={form.saving}
                            description={field.description && $t(field.description)}
                            change={value => void change(field.id, value)} />
                    {/if}
                    {#if failure === field.id}<InlineStatus tone="error" message={$t("settings.saveError")} />{/if}
                {/each}
            {/if}
        </SettingsGroup>
    {/each}
</SettingsContent>
