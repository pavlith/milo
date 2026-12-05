<script lang="ts">
    import { Select } from "@milo-platform/ui/select";
    import Activity from "@lucide/svelte/icons/activity";
    import Info from "@lucide/svelte/icons/info";
    import Puzzle from "@lucide/svelte/icons/puzzle";
    import Terminal from "@lucide/svelte/icons/terminal";
    import { ToggleGroup } from "bits-ui";
    import { Button } from "@milo-platform/ui/button";
    import { Switch } from "@milo-platform/ui/switch";
    import { t } from "$lib/i18n";
    import { actionIDs, workbenchOwner } from "@milo-platform/workbench/actions/ids";
    import { availableSettingsCategory, filterSettings, filterSettingsPages, groupSettings } from "$lib/modules/settings/entries";
    import { themeID } from "$lib/modules/settings/ids";
    import type { ThemeMode } from "$lib/platform/types";
    import { useSystemState } from "$lib/modules/system-state";
    import type { Setting } from "../../../../../bindings/github.com/pavlith/milo/services/settings/models";
    import ListItem from "@milo-platform/workbench/mobile/components/list-item.svelte";
    import SearchField from "@milo-platform/workbench/mobile/components/search-field.svelte";
    import Section from "@milo-platform/workbench/mobile/components/section.svelte";
    import State from "@milo-platform/workbench/mobile/components/state.svelte";
    import { aboutAction, getMobileContext } from "../context";
    import { diagnosticsId } from "../diagnostics";
    import { extensionsAction } from "../extensions";
    import { isThemeMode, themeModes } from "../preferences";
    import { mobileSetting } from "../system";

    const {
        preferences,
        settingsCategory,
        runtime: { actions, contributions: { settingsPages }, lifetime },
        openSettingsPage,
        openResource,
    } = getMobileContext();
    const { settings, settingPending, updateSetting, resetSettingsCategory } = useSystemState();
    let query = $state("");
    let failed = $state(false);
    const entries = $derived($settings.status === "ready" ? ($settings.value.entries ?? []).filter(mobileSetting) : []);
    const grouped = $derived(groupSettings(entries));
    const categories = $derived([...grouped.keys()]);
    const category = $derived(availableSettingsCategory(categories, $settingsCategory ?? "appearance"));
    const categoryEntries = $derived(grouped.get(category) ?? []);
    const searching = $derived(!!query.trim());
    const results = $derived(searching ? filterSettings(entries, query, $t) : categoryEntries);
    const pages = $derived(filterSettingsPages($settingsPages, query, $t));
    const themeEntry = $derived(entries.find(({ schema }) => schema.id === themeID));

    async function change(run: () => PromiseLike<unknown> | undefined, sessionTheme?: ThemeMode | "reset") {
        failed = false;
        try {
            if (sessionTheme !== undefined && !(await preferences.finishMigration())) {
                throw new Error("could not finish the mobile theme migration");
            }
            if (lifetime.signal.aborted) return;
            await run();
            if (sessionTheme !== undefined) preferences.setSessionTheme(undefined);
        } catch {
            if (lifetime.signal.aborted) return;
            failed = true;
            if (isThemeMode(sessionTheme)) preferences.setSessionTheme(sessionTheme);
        }
    }

    function selectTheme(value: string) {
        if (!isThemeMode(value)) return;
        if (themeEntry) {
            const { schema } = themeEntry;
            void change(() => updateSetting(schema, (api) => api.Set(schema.id, { text: value })), value);
        } else {
            preferences.setSessionTheme(value);
        }
    }

    function reset(entry: Setting) {
        const { schema } = entry;
        if (schema.id === themeID && !entry.overridden) {
            preferences.setSessionTheme(undefined);
            return;
        }
        void change(
            () => updateSetting(schema, (api) => api.Reset(schema.id)),
            schema.id === themeID ? "reset" : undefined
        );
    }
</script>

{#snippet themeOptions(label: string, modes: readonly string[], disabled = false)}
    <ToggleGroup.Root
        type="single"
        bind:value={() => $preferences.mode, selectTheme}
        aria-labelledby={label}
        class="mobile-theme-options"
        {disabled}
    >
        {#each modes as mode (mode)}
            <ToggleGroup.Item value={mode} class="ui-focus">
                {$t("settings.option." + mode)}
            </ToggleGroup.Item>
        {/each}
    </ToggleGroup.Root>
{/snippet}

{#if failed}
    <State state="error" message={$t("mobile.settings.saveError")} />
{/if}
{#if $preferences.temporary || $preferences.migrationFailed}
    <State state="error" message={$t("mobile.settings.storageUnavailable")} />
{/if}

{#if $settings.status === "loading"}
    <State state="loading" message={$t("system.loading")} />
{:else if $settings.status === "error"}
    <State state="error" message={$t("mobile.system.loadError", $t("tab.settings"))} />
    <div class="mobile-panel grid gap-2 p-3">
        <p id="mobile-session-theme">{$t("settings.theme")}</p>
        {@render themeOptions("mobile-session-theme", themeModes)}
    </div>
{:else}
    <SearchField bind:value={query} label={$t("settings.search")} />
    {#if !searching}
        <label class="grid gap-1">
            <span class="font-medium">{$t("settings.categories")}</span>
            <Select
                class="mobile-select"
                value={category}
                onchange={(event) => settingsCategory.set(event.currentTarget.value)}
            >
                {#each categories as item (item)}
                    <option value={item}>{$t("settings.category." + item)}</option>
                {/each}
            </Select>
        </label>
    {/if}

    <Section title={$t(searching ? "settings.results" : "settings.category." + category)}>
        {#each results as entry (entry.schema.id)}
            {@const { schema, value, overridden } = entry}
            {@const id = "mobile-setting-" + schema.id}
            {@const busy = settingPending(schema) || (schema.id === themeID && $preferences.migrating)}
            <li class="mobile-record">
                {#if schema.kind === "boolean"}
                    <label class="flex min-h-(--mobile-touch) items-center justify-between gap-3" for={id}>
                        <span class="font-semibold" id={id + "-label"}>{$t(schema.label)}</span>
                        <Switch
                            {id}
                            aria-labelledby={id + "-label"}
                            aria-describedby={id + "-description"}
                            bind:checked={
                                () => value.enabled ?? false,
                                (enabled) =>
                                    void change(() => updateSetting(schema, (api) => api.Set(schema.id, { enabled })))
                            }
                            disabled={busy}
                        />
                    </label>
                {:else}
                    <p class="font-semibold" id={id + "-label"}>{$t(schema.label)}</p>
                {/if}
                <p class="text-muted-foreground" id={id + "-description"}>
                    {$t(schema.id === themeID ? "mobile.settings.themeDescription" : schema.description)}
                </p>
                {#if schema.id === themeID}
                    {@render themeOptions(id + "-label", schema.options ?? themeModes, busy)}
                {:else if schema.kind === "choice"}
                    <Select
                        class="mobile-select"
                        aria-labelledby={id + "-label"}
                        aria-describedby={id + "-description"}
                        value={value.text}
                        disabled={busy}
                        onchange={(event) => {
                            const text = event.currentTarget.value;
                            event.currentTarget.value = value.text ?? "";
                            void change(() => updateSetting(schema, (api) => api.Set(schema.id, { text })));
                        }}
                    >
                        {#each schema.options ?? [] as option (option)}
                            <option value={option}>{$t("settings.option." + option)}</option>
                        {/each}
                    </Select>
                {/if}
                {#if overridden || (schema.id === themeID && $preferences.temporary)}
                    <Button
                        class="self-start"
                        variant="outline"
                        aria-label={$t("settings.resetNamed", $t(schema.label))}
                        disabled={busy}
                        onclick={() => reset(entry)}
                    >
                        {$t("settings.reset")}
                    </Button>
                {/if}
            </li>
        {:else}
            <li class="mobile-record text-muted-foreground">{$t("settings.empty")}</li>
        {/each}
    </Section>
    {#if !searching && categoryEntries.some(({ overridden }) => overridden)}
        <Button
            class="self-start"
            variant="outline"
            disabled={categoryEntries.some(
                ({ schema }) => settingPending(schema) || (schema.id === themeID && $preferences.migrating)
            )}
            onclick={() =>
                void change(
                    () => resetSettingsCategory(category, categoryEntries),
                    category === "appearance" ? "reset" : undefined
                )}
        >
            {$t("settings.resetCategory")}
        </Button>
    {/if}
{/if}

{#if pages.length}
    <Section title={$t("settings.extensionPages")}>
        {#each pages as page (page.id)}
            <ListItem title={$t(page.title)} description={page.description && $t(page.description)} icon={page.icon ?? Puzzle} navigates onclick={() => openSettingsPage(page.id)} />
        {/each}
    </Section>
{/if}

<Section title={$t("mobile.system.title")}>
    <ListItem
        title={$t("extensions.title")}
        icon={Puzzle}
        navigates
        onclick={() => void actions.invoke({ id: extensionsAction }, workbenchOwner, { signal: lifetime.signal })}
    />
    <ListItem
        title={$t("output.title")}
        icon={Terminal}
        navigates
        onclick={() => void actions.invoke({ id: actionIDs.output }, workbenchOwner, { signal: lifetime.signal })}
    />
    <ListItem
        title={$t("mobile.diagnostics.title")}
        icon={Activity}
        navigates
        onclick={() => void openResource(diagnosticsId)}
    />
    <ListItem
        title={$t("mobile.about")}
        icon={Info}
        navigates
        onclick={() => void actions.invoke({ id: aboutAction }, workbenchOwner, { signal: lifetime.signal })}
    />
</Section>
