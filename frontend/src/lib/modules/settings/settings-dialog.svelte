<script lang="ts">
    import { themeID } from "./state";
    import { AppearanceSettings, useAppearance } from '@pavlith/ide/appearance';
    import { SettingsContent, SettingsGroup, SettingsRow } from "@milo-platform/ui/settings";
    import ModalDialog from "@milo-platform/ui/modal-dialog";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import SettingControl from "./setting-control.svelte";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import ContributionContent from "@pavlith/ide/presentation/contribution-content.svelte";
    import type { SettingsPage } from "@pavlith/ide/runtime/contributions";
    import type { Readable } from "svelte/store";
    import { horizontalScroll } from "@pavlith/ide/presentation/horizontal-scroll";
    import * as AlertDialog from "@milo-platform/ui/alert-dialog";
    import { Button } from "@milo-platform/ui/button";
    import * as Dialog from "@milo-platform/ui/dialog";
    import { t } from "$lib/i18n";
    import { PanelsTopLeft, Puzzle, RotateCcw, Settings, SunMoon } from "@lucide/svelte";
    import { onDestroy } from "svelte";
    import { SvelteSet } from "svelte/reactivity";
    import type { Setting } from "../../../../bindings/github.com/pavlith/milo/services/settings/models";
    import {
        availableSettingsCategory,
        desktopSettingsCategories,
        desktopGeneralGroups,
        groupSettings,
        filterSettings,
        filterSettingsPages,
        filterSettingsSections,
        settingOptionLabel,
    } from "./entries";
    import { useSystemState } from "../system-state";
    import { type SettingsNavigation, settingsFocus, settingsOpen } from "./dialog";

    const appearance = useAppearance();
    const { settings, settingPending, updateSetting, resetSettingsCategory } = useSystemState();
    let {
        selectedCategory,
        selectedSection,
        selectCategory,
        management,
        pages,
    }: SettingsNavigation & { pages: Readable<readonly SettingsPage[]> } = $props();
    onDestroy(() => settingsOpen.set(false));
    const categoryIcons: Record<string, typeof Settings> = {
        general: Settings,
        appearance: SunMoon,
        workbench: PanelsTopLeft,
    };
    let confirmation = $state<string>();
    const errors = new SvelteSet<string>();
    let resetting = $state(false);
    let resetFailed = $state(false);
    let body = $state<HTMLDivElement | null>(null);
    let search = $state<HTMLInputElement | null>(null);
    let query = $state("");
    const searching = $derived(!!query.trim());
    function navigate(id: string, section?: string) { query = ""; selectCategory(id, section); }
    $effect(() => {
        if (!$settingsOpen) {
            confirmation = undefined;
            query = "";
            errors.clear();
            resetFailed = false;
        }
    });
    const all = $derived($settings.status === "ready" ? ($settings.value.entries ?? []).filter(entry => entry.schema.kind !== "text") : []);
    const matchedSettings = $derived(filterSettings(all, query, $t));
    const matchedPages = $derived(filterSettingsPages($pages, query, $t));
    const matchedSections = $derived(filterSettingsSections($pages, query, $t));
    let grouped = $derived(groupSettings(all));
    let categories = $derived(desktopSettingsCategories([...grouped.keys()]));
    let managing = $derived($selectedCategory === "plugins");
    let page = $derived($pages.find(({ id }) => id === $selectedCategory));
    const corePageIDs = ["milo.agent.providers", "milo.audio.settings", "milo.graph.preferences"];
    const corePages = $derived(corePageIDs.flatMap(id => $pages.filter(item => item.id === id)));
    const pluginPages = $derived($pages.filter(item => !corePageIDs.includes(item.id)));
    let previousPage: string | undefined;
    $effect(() => {
        if (previousPage === $selectedCategory && !page) {
            selectCategory(availableSettingsCategory(categories, "general"));
        }
        previousPage = page?.id;
    });
    let category = $derived(availableSettingsCategory(categories, $selectedCategory));
    let categoryEntries = $derived(grouped.get(category) ?? []);
    let generalGroups = $derived(desktopGeneralGroups(categoryEntries));
    $effect(() => {
        // Reset the scroll position for navigation, not for individual preference updates.
        void $selectedCategory;
        void searching;
        if (body) body.scrollTop = 0;
    });
    let canReset = $derived(
        categoryEntries.some(({ overridden }) => overridden) &&
            !categoryEntries.some(({ schema }) => settingPending(schema))
    );
    const categoryLabel = (category: string) => {
        const key = "settings.category." + category;
        const label = $t(key);
        return label === key ? category : label;
    };
    const choiceLabel = (value: string) => settingOptionLabel(value, $t);

    async function change(id: string, run: () => PromiseLike<unknown> | undefined) {
        errors.delete(id);
        try {
            await run();
        } catch {
            if ($settingsOpen) errors.add(id);
        }
    }

    async function resetCategory(target: string) {
        if (resetting) return;
        resetting = true;
        resetFailed = false;
        const entries = all.filter(({ schema }) => schema.category === target);
        try {
            await resetSettingsCategory(target, entries);
            for (const { schema } of entries) errors.delete(schema.id);
            confirmation = undefined;
        } catch {
            resetFailed = true;
        } finally {
            resetting = false;
        }
    }
</script>

{#snippet settingRow(entry: Setting)}
    {@const { schema, value, overridden } = entry}
    {@const busy = settingPending(schema)}
    {@const descriptionID = schema.id + "-description"}
    <SettingsRow>
        <div class="space-y-1">
            <label id={schema.id + "-label"} for={schema.id} class="text-sm font-medium">
                {$t(schema.label)}
            </label>
            <div id={descriptionID} class="text-muted-foreground text-xs">
                {#if schema.description}<p>{$t(schema.description)}</p>{/if}
                {#if overridden}
                    <p class="mt-1 flex flex-wrap items-center gap-x-2">
                        <span class="bg-muted text-foreground rounded-sm px-1">{$t("settings.overridden")}</span>
                        <span>{$t("settings.defaultValue", schema.kind === "choice"
                            ? choiceLabel(schema.default.text ?? "")
                            : $t(schema.default.enabled ? "settings.enabled" : "settings.disabled"))}</span>
                    </p>
                {/if}
                {#if busy}<InlineStatus message={$t("settings.saving")} />{/if}
                {#if errors.has(schema.id)}<InlineStatus tone="error" message={$t("settings.saveError")} />{/if}
            </div>
        </div>
        {#snippet actions()}
            <SettingControl id={schema.id} kind={schema.kind} text={value.text} enabled={value.enabled}
                options={schema.options} describedBy={descriptionID} labelledBy={schema.id + "-label"}
                disabled={busy} class="milo-settings-select"
                change={(next) => void change(schema.id, () => updateSetting(schema, (api) => api.Set(schema.id, next)))} />
            <Button size="icon" variant="ghost" disabled={!overridden || busy}
                title={$t("settings.resetNamed", $t(schema.label))}
                aria-label={$t("settings.resetNamed", $t(schema.label))}
                onclick={() => void change(schema.id, () => updateSetting(schema, (api) => api.Reset(schema.id)))}>
                <RotateCcw />
            </Button>
        {/snippet}
    </SettingsRow>
{/snippet}

{#snippet pageButton(item: SettingsPage)}
    {@const Icon = item.icon ?? Puzzle}
    <Button
        variant="ghost"
        size="xs"
        class={[
            "max-w-full justify-start",
            !searching && page?.id === item.id && "bg-selection text-selection-foreground",
        ]}
        aria-current={!searching && page?.id === item.id ? "page" : undefined}
        title={$t(item.title)}
        onclick={() => navigate(item.id)}
    >
        <Icon />
        <span class="truncate">{$t(item.title)}</span>
    </Button>
{/snippet}

<Dialog.Root bind:open={$settingsOpen}>
    <ModalDialog
        size="lg"
        title={$t(managing ? "plugins.title" : "tab.settings")}
        closeLabel={$t("workbench.layout.close", $t(managing ? "plugins.title" : "tab.settings"))}
        onCloseAutoFocus={settingsFocus.restore}
        class="@container/settings h-[min(40rem,calc(100dvh-2rem))]"
    >
        <Dialog.Description class="sr-only">{$t("settings.description")}</Dialog.Description>
        {#if managing}
            {#if $management}
                {@const Management = $management}
                <Management />
            {/if}
        {:else}
        <div class="shrink-0 border-b px-4 py-2">
            <SearchInput bind:ref={search} value={query} label={$t("settings.search")} clearLabel={$t("settings.clearSearch")}
                maxlength={256} change={value => { query = value; }} />
        </div>
        <div class="flex min-h-0 flex-1 flex-col @xl/settings:flex-row">
            <nav
                use:horizontalScroll
                aria-label={$t("settings.categories")}
                class="bg-sidebar flex shrink-0 scrollbar-thin gap-1 overflow-x-auto border-b p-1.5 @xl/settings:w-44 @xl/settings:flex-col @xl/settings:overflow-y-auto @xl/settings:border-e @xl/settings:border-b-0"
            >
                {#each categories as item (item)}
                    {@const Icon = categoryIcons[item] ?? Settings}
                    {@const active = !searching && !page && item === category}
                    <Button
                        variant="ghost"
                        size="xs"
                        class={["max-w-full justify-start", active && "bg-selection text-selection-foreground"]}
                        title={categoryLabel(item)}
                        aria-current={active ? "page" : undefined}
                        onclick={() => navigate(item)}
                    >
                        <Icon />
                        <span class="truncate">{categoryLabel(item)}</span>
                    </Button>
                {/each}
                {#each corePages as item (item.id)}
                    {@render pageButton(item)}
                {/each}
                {#if pluginPages.length}
                    <span class="text-muted-foreground shrink-0 self-center px-2 pt-3 pb-1 text-xs font-medium @xl/settings:self-start">
                        {$t("settings.pluginPages")}
                    </span>
                    {#each pluginPages as item (item.id)}
                        {@render pageButton(item)}
                    {/each}
                {/if}
            </nav>
            <section class="flex min-h-0 min-w-0 flex-1 flex-col">
                <header class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b px-4 py-2.5">
                    <div class="min-w-0 flex-1">
                        <div class="flex flex-wrap items-baseline gap-2">
                            <h2 class="text-sm font-semibold">{searching ? $t("settings.results") : page ? $t(page.title) : categoryLabel(category)}</h2>
                        </div>
                        {#if !searching && page?.description && $t(page.description)}
                            <p class="text-muted-foreground mt-1 text-xs">{$t(page.description)}</p>
                        {/if}
                    </div>
                    {#if !searching && !page && $settings.status === "ready"}
                        <Button size="xs" variant="ghost" disabled={!canReset} onclick={() => { resetFailed = false; confirmation = category; }}>
                            <RotateCcw />{$t("settings.resetCategory")}
                        </Button>
                    {/if}
                </header>
                {#if searching}
                    <SettingsContent bind:ref={body}>
                        {#if matchedPages.length || matchedSections.length}
                            <SettingsGroup title={$t("settings.pluginPages")}>
                                {#each matchedPages as item (item.id)}
                                    <SettingsRow>
                                        <strong>{$t(item.title)}</strong>
                                        {#if item.description}<p class="milo-settings-description">{$t(item.description)}</p>{/if}
                                        {#snippet actions()}
                                            <Button variant="outline" onclick={() => navigate(item.id)}>{$t("tab.settings")}</Button>
                                        {/snippet}
                                    </SettingsRow>
                                {/each}
                                {#each matchedSections as { page: item, section } (item.id + ":" + section.id)}
                                    <SettingsRow>
                                        <strong>{$t(section.title)}</strong>
                                        <p class="milo-settings-description">{$t(item.title)}</p>
                                        {#snippet actions()}
                                            <Button variant="outline" onclick={() => navigate(item.id, section.id)}>{$t("tab.settings")}</Button>
                                        {/snippet}
                                    </SettingsRow>
                                {/each}
                            </SettingsGroup>
                        {/if}
                        {#if $settings.status === "loading"}
                            <LoadingState message={$t("system.loading")} />
                        {:else if $settings.status === "error"}
                            <ErrorState message={$t($settings.error)} />
                        {:else}
                            {#each matchedSettings as entry (entry.schema.id)}
                                {@render settingRow(entry)}
                            {:else}
                                {#if !matchedPages.length && !matchedSections.length}<EmptyState message={$t("settings.empty")} />{/if}
                            {/each}
                        {/if}
                    </SettingsContent>
                {:else if !page}
                    {@render coreSettings()}
                {/if}
                {#if page}
                    {#key page}
                        {#key $selectedSection}
                            <div class={searching ? "hidden" : "flex min-h-0 flex-1 flex-col"} inert={searching}>
                                <ContributionContent entry={page} props={{ section: $selectedSection }} />
                            </div>
                        {/key}
                    {/key}
                {/if}
                {#snippet coreSettings()}
                    <SettingsContent bind:ref={body}>
                        {#if $settings.status === "loading"}
                            <LoadingState class="py-2" message={$t("system.loading")} />
                        {:else if $settings.status === "error"}
                            <ErrorState class="py-2" message={$t($settings.error)} />
                        {:else}
                            {#if category === "general"}
                                {#each generalGroups as group (group.title)}
                                    <SettingsGroup title={$t(group.title)}>
                                        {#each group.entries as entry (entry.schema.id)}
                                            {@render settingRow(entry)}
                                        {/each}
                                    </SettingsGroup>
                                {/each}
                            {:else}
                                {#if category === 'appearance'}<AppearanceSettings {appearance} />{/if}
                                {#each categoryEntries.filter(entry => category !== "appearance" || entry.schema.id !== themeID) as entry (entry.schema.id)}
                                    {@render settingRow(entry)}
                                {:else}
                                    <EmptyState class="py-3" message={$t("settings.empty")} />
                                {/each}
                            {/if}
                        {/if}
                    </SettingsContent>
                {/snippet}
            </section>
        </div>
        {/if}
        <AlertDialog.Root
            open={confirmation !== undefined}
            onOpenChange={(open) => {
                if (!open && !resetting) confirmation = undefined;
            }}
        >
            {#if confirmation}
                {@const target = confirmation}
                <AlertDialog.Content onEscapeKeydown={(event) => { if (resetting) event.preventDefault(); }}>
                    <AlertDialog.Header>
                        <AlertDialog.Title>{$t("settings.resetCategory")}</AlertDialog.Title>
                        <AlertDialog.Description>
                            {$t("settings.confirm", categoryLabel(target))}
                        </AlertDialog.Description>
                    </AlertDialog.Header>
                    {#if resetFailed}<ErrorState message={$t("settings.saveError")} />{/if}
                    <AlertDialog.Footer>
                        <AlertDialog.Cancel disabled={resetting}>{$t("system.cancel")}</AlertDialog.Cancel>
                        <Button loading={resetting} onclick={() => void resetCategory(target)}>{$t("settings.reset")}</Button>
                    </AlertDialog.Footer>
                </AlertDialog.Content>
            {/if}
        </AlertDialog.Root>
    </ModalDialog>
</Dialog.Root>
