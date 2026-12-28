<script lang="ts">
    import { shellThemes } from "$lib/appearance.svelte";
    import { themeID } from "./state";
    import { appearanceFields, appearanceDefaults, appearanceChanged, AppearanceSettings, useAppearance } from '@pavlith/ide/appearance';
    import { SettingsContent, SettingsGroup, SettingsRow, SettingsToggle, SettingsChoice } from "@milo-platform/ui/settings";
    import ModalDialog from "@milo-platform/ui/modal-dialog";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { EmptyState } from "@milo-platform/ui/empty-state";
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
    import { SvelteMap, SvelteSet } from "svelte/reactivity";
    import type { Setting } from "../../../../bindings/github.com/pavlith/milo/services/settings/models";
    import {
        availableSettingsCategory,
        desktopSettingsCategories,
        desktopGeneralGroups,
        groupSettings,
        settingsIndex,
        searchSettings,
        highlightSettingMatch,
        settingsSearchTerms,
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
    const terms = $derived(settingsSearchTerms(query));
    const index = $derived(settingsIndex(all, $pages, appearanceFields(appearance), $t));
    const results = $derived(searching ? searchSettings(index, query) : []);
    const statuses = new SvelteMap<SettingsPage, { dirty: boolean; saving: boolean }>();
    let discard = $state(false);
    const saving = $derived([...statuses.values()].some(state => state.saving));
    function setStatus(item: SettingsPage, dirty: boolean, saving: boolean) {
        if (dirty || saving) statuses.set(item, { dirty, saving });
        else statuses.delete(item);
    }
    function close() {
        if (saving || resetting || confirmation || discard) return;
        if (statuses.size) discard = true;
        else settingsOpen.set(false);
    }
    function dismiss(event: Event) { event.preventDefault(); close(); }
    $effect(() => {
        for (const item of statuses.keys()) if (!$settingsOpen || !$pages.includes(item)) statuses.delete(item);
        if (!$settingsOpen) discard = false;
    });
    let grouped = $derived(groupSettings(all));
    let categories = $derived(desktopSettingsCategories([...grouped.keys()]));
    let managing = $derived($selectedCategory === "plugins");
    let page = $derived($pages.find(({ id }) => id === $selectedCategory));
    const corePages = $derived($pages.filter(item => item.category === "core"));
    const pluginPages = $derived($pages.filter(item => item.category !== "core"));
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
        if (body && (searching || !$selectedSection)) body.scrollTop = 0;
    });
    let canReset = $derived(
        (categoryEntries.some(({ overridden }) => overridden) ||
            (category === "appearance" && appearanceChanged(appearance.prefs.getSettings()))) &&
            !appearance.userThemes.busy &&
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
            if (target === "appearance") appearance.prefs.update(appearanceDefaults);
            for (const { schema } of entries) errors.delete(schema.id);
            confirmation = undefined;
        } catch {
            resetFailed = true;
        } finally {
            resetting = false;
        }
    }
    function changeTheme(id: string) {
        const entry = all.find(entry => entry.schema.id === themeID);
        const text = Object.entries(shellThemes).find(([, theme]) => theme === id)?.[0];
        if (!entry || !text || entry.value.text === text) {
            errors.delete(themeID);
            appearance.prefs.theme = id;
            return;
        }
        void change(themeID, async () => {
            await updateSetting(entry.schema, api => api.Set(themeID, { text }));
            appearance.prefs.theme = id;
        });
    }
</script>

{#snippet highlighted(value: string)}
    {#each highlightSettingMatch(value, terms) as part}
        {#if part.match}<mark>{part.text}</mark>{:else}{part.text}{/if}
    {/each}
{/snippet}

{#snippet settingRow(entry: Setting)}
    {@const { schema, value, overridden } = entry}
    {@const busy = settingPending(schema)}
    {@const label = $t(schema.label)}
    {@const description = schema.description ? $t(schema.description) : undefined}
    {#snippet feedback()}
        {#if overridden}
            <p class="milo-settings-description">
                {$t("settings.overridden")} · {$t("settings.defaultValue", schema.kind === "choice"
                    ? choiceLabel(schema.default.text ?? "")
                    : $t(schema.default.enabled ? "settings.enabled" : "settings.disabled"))}
            </p>
        {/if}
        {#if busy}<InlineStatus message={$t("settings.saving")} />{/if}
        {#if errors.has(schema.id)}<InlineStatus tone="error" message={$t("settings.saveError")} />{/if}
    {/snippet}
    {#snippet after()}
        <Button size="icon" variant="ghost" disabled={!overridden || busy}
            title={$t("settings.resetNamed", label)} aria-label={$t("settings.resetNamed", label)}
            onclick={() => void change(schema.id, () => updateSetting(schema, api => api.Reset(schema.id)))}>
            <RotateCcw />
        </Button>
    {/snippet}
    {#if schema.kind === "choice"}
        <SettingsChoice fieldID={schema.id} {label} {description} {feedback} {after} disabled={busy}
            value={value.text ?? ""} options={(schema.options ?? []).map(value => ({ value, label: choiceLabel(value) }))}
            change={text => void change(schema.id, () => updateSetting(schema, api => api.Set(schema.id, { text })))} />
    {:else}
        <SettingsToggle fieldID={schema.id} {label} {description} {feedback} {after} disabled={busy}
            checked={value.enabled ?? false}
            change={enabled => void change(schema.id, () => updateSetting(schema, api => api.Set(schema.id, { enabled })))} />
    {/if}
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

<Dialog.Root open={$settingsOpen} onOpenChange={open => { if (!open) close(); }}>
    <ModalDialog
        requestClose={close} onEscapeKeydown={dismiss} onInteractOutside={dismiss}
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
                maxlength={256} change={value => {
                    if (value && !query && $selectedSection) selectedSection.set(undefined);
                    query = value;
                }} />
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
                            <h2 aria-live="polite" class="text-sm font-semibold">{searching ? $t("settings.results") + " (" + results.length + ")" : page ? $t(page.title) : categoryLabel(category)}</h2>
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
                        {#each [false, true] as plugin}
                            {@const matches = results.filter(result => !!result.plugin === plugin)}
                            {#if matches.length}
                                <SettingsGroup title={$t(plugin ? "settings.pluginPages" : "settings.builtIn")}>
                                    {#each matches as item (item.id)}
                                        <SettingsRow>
                                            <strong>{@render highlighted(item.title)}</strong>
                                            <p class="milo-settings-description">{@render highlighted(item.description)}</p>
                                            {#if terms.some(term => item.id.toLowerCase().includes(term))}
                                                <p class="milo-settings-description">{@render highlighted(item.id)}</p>
                                            {/if}
                                            {#each item.options ?? [] as option}
                                                {#if terms.some(term => option.toLowerCase().includes(term))}
                                                    <p class="milo-settings-description">{@render highlighted(option)}</p>
                                                {/if}
                                            {/each}
                                            {#snippet actions()}
                                                <Button variant="outline" aria-label={item.description + " · " + item.title}
                                                    onclick={() => navigate(item.category, item.section)}>{$t("tab.settings")}</Button>
                                            {/snippet}
                                        </SettingsRow>
                                    {/each}
                                </SettingsGroup>
                            {/if}
                        {/each}
                        {#if $settings.status === "loading"}<LoadingState message={$t("system.loading")} />
                        {:else if $settings.status === "error"}<ErrorState message={$t($settings.error)} />
                        {:else if !results.length}<EmptyState message={$t("settings.empty")} />{/if}
                    </SettingsContent>
                {:else if !page}
                    {@render coreSettings()}
                {/if}
                {#each $pages as item (item)}
                    {#if item === page || statuses.has(item)}
                        {@const active = !searching && item === page}
                        {@const section = active ? $selectedSection : undefined}
                        {@const group = item.sections?.find(group => group.fields?.some(field => field.id === section))}
                        <div class={active ? "flex min-h-0 flex-1 flex-col" : "hidden"} inert={!active}>
                            <ContributionContent entry={item} props={{
                                section, group: group?.id, active,
                                setStatus: (dirty: boolean, saving: boolean) => setStatus(item, dirty, saving),
                                requestClose: close,
                            }} />
                        </div>
                    {/if}
                {/each}
                {#snippet coreSettings()}
                    <SettingsContent bind:ref={body} focus={$selectedSection}>
                        {#if $settings.status === "loading"}
                            <LoadingState class="py-2" message={$t("system.loading")} />
                        {:else if $settings.status === "error"}
                            <ErrorState class="py-2" message={$t($settings.error)} />
                        {:else}
                            {#if category === "general"}
                                {#each generalGroups as group (group.title)}
                                    <SettingsGroup fieldID={group.title} title={$t(group.title)}>
                                        {#each group.entries as entry (entry.schema.id)}
                                            {@render settingRow(entry)}
                                        {/each}
                                    </SettingsGroup>
                                {/each}
                            {:else}
                                {#if category === "appearance"}
                                    {@const themePending = categoryEntries.some(({ schema }) => settingPending(schema))}
                                    <AppearanceSettings {appearance} {changeTheme} {themePending}>
                                        {#snippet themeFeedback()}
                                            {#if themePending}<InlineStatus message={$t("settings.saving")} />{/if}
                                            {#if errors.has(themeID)}<InlineStatus tone="error" message={$t("settings.saveError")} />{/if}
                                        {/snippet}
                                    </AppearanceSettings>
                                {/if}
                                {@const other = categoryEntries.filter(entry => entry.schema.id !== themeID)}
                                {#if other.length}
                                    <SettingsGroup fieldID="settings.group.preferences" title={$t("settings.group.preferences")}>
                                        {#each other as entry (entry.schema.id)}{@render settingRow(entry)}{/each}
                                    </SettingsGroup>
                                {/if}
                            {/if}
                        {/if}
                    </SettingsContent>
                {/snippet}
            </section>
        </div>
        {/if}
        <AlertDialog.Root bind:open={discard}>
            <AlertDialog.Content>
                <AlertDialog.Header>
                    <AlertDialog.Title>{$t("workbench.editor.unsaved")}</AlertDialog.Title>
                    <AlertDialog.Description>{$t("settings.discard")}</AlertDialog.Description>
                </AlertDialog.Header>
                <AlertDialog.Footer>
                    <AlertDialog.Cancel>{$t("system.cancel")}</AlertDialog.Cancel>
                    <Button variant="destructive" disabled={saving} onclick={() => { discard = false; settingsOpen.set(false); }}>
                        {$t("workbench.editor.discard")}
                    </Button>
                </AlertDialog.Footer>
            </AlertDialog.Content>
        </AlertDialog.Root>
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
