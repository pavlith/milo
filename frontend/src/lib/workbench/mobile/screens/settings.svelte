<script lang="ts">
    import Activity from "@lucide/svelte/icons/activity";
    import Info from "@lucide/svelte/icons/info";
    import { ToggleGroup } from "bits-ui";
    import { t } from "$lib/i18n";
    import type { ThemeMode } from "$lib/platform/types";
    import ListItem from "../components/list-item.svelte";
    import Section from "../components/section.svelte";
    import State from "../components/state.svelte";
    import { aboutId, getMobileContext } from "../context";
    import { diagnosticsId } from "../diagnostics";
    import { version } from "../../../../../package.json";

    const { preferences, diagnostics, navigation, openResource } = getMobileContext();
    const modes = ["system", "light", "dark"] as const;
    function select(mode: string) {
        if (modes.includes(mode as ThemeMode)) preferences.setTheme(mode as ThemeMode);
    }
</script>

<section class="mobile-section" aria-labelledby="mobile-appearance">
    <h2 id="mobile-appearance">{$t("settings.category.appearance")}</h2>
    <div class="mobile-panel grid gap-2 p-3">
        <p id="mobile-color-theme" class="text-muted-foreground">{$t("settings.theme")}</p>
        <ToggleGroup.Root
            type="single"
            value={$preferences.mode}
            onValueChange={select}
            aria-labelledby="mobile-color-theme"
            class="mobile-theme-options"
        >
            {#each modes as mode (mode)}
                <ToggleGroup.Item value={mode} class="ui-focus">
                    {$t("settings.option." + mode)}
                </ToggleGroup.Item>
            {/each}
        </ToggleGroup.Root>
    </div>
    {#if !$preferences.available}
        <State state="error" message={$t("mobile.settings.storageUnavailable")} />
    {/if}
</section>

<Section title={$t("settings.category.general")}>
    <ListItem
        title={$t("mobile.about")}
        description={$t("mobile.version", $diagnostics.info?.version ?? version)}
        icon={Info}
        navigates
        onclick={() => navigation.openScreen(aboutId)}
    />
    <ListItem
        title={$t("mobile.diagnostics.title")}
        icon={Activity}
        navigates
        onclick={() => void openResource(diagnosticsId)}
    />
</Section>
