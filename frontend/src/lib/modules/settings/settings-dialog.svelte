<script lang="ts">
    import { SettingsContent, SettingsGroup, SettingsRow } from "@milo-platform/ui/settings";
    import ModalDialog from "@milo-platform/ui/modal-dialog";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import SettingControl from "./setting-control.svelte";
    import ContributionContent from "@milo-platform/workbench/components/contribution-content.svelte";
    import type { SettingsPage } from "@milo-platform/workbench/contributions";
    import type { Readable } from "svelte/store";
    import { horizontalScroll } from "@milo-platform/workbench/components/horizontal-scroll";
    import * as AlertDialog from "@milo-platform/ui/alert-dialog";
    import { Button } from "@milo-platform/ui/button";
    import * as Dialog from "@milo-platform/ui/dialog";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import { t } from "$lib/i18n";
    import { PanelsTopLeft, Puzzle, RotateCcw, Settings, SunMoon } from "@lucide/svelte";
    import { onDestroy } from "svelte";
    import { SvelteSet } from "svelte/reactivity";
    import type { Setting } from "../../../../bindings/github.com/pavlith/milo/services/settings/models";
    import {
        availableSettingsCategory,
        desktopSettingsCategories,
        desktopGeneralGroups,
        filterSettings,
        filterSettingsPages,
        groupSettings,
        highlightSettingMatch,
        settingsSearchTerms,
        settingOptionLabel,
    } from "./entries";
    import { useSystemState } from "../system-state";
    import { type SettingsNavigation, settingsFocus, settingsOpen } from "./dialog";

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
        plugins: Puzzle,
    };
    let query = $state("");
    let search = $state<HTMLInputElement | null>(null);
    let confirmation = $state<string>();
    const errors = new SvelteSet<string>();
    let resetting = $state(false);
    let resetFailed = $state(false);
    let body = $state<HTMLDivElement | null>(null);
    $effect(() => {
        if (!$settingsOpen) {
            query = "";
            confirmation = undefined;
            errors.clear();
            resetFailed = false;
        }
    });
    let terms = $derived(settingsSearchTerms(query));
    let all = $derived($settings.status === "ready" ? ($settings.value.entries ?? []) : []);
    let grouped = $derived(groupSettings(all));
    let categories = $derived([...desktopSettingsCategories([...grouped.keys()]), "plugins"]);
    let page = $derived($pages.find(({ id }) => id === $selectedCategory));
    let pageResults = $derived(terms.length ? filterSettingsPages($pages, query, $t) : []);
    let previousPage: string | undefined;
    $effect(() => {
        if (previousPage === $selectedCategory && !page) {
            selectCategory(availableSettingsCategory(categories, "general"));
            if ($settingsOpen) search?.focus({ preventScroll: true });
        }
        previousPage = page?.id;
    });
    let category = $derived(availableSettingsCategory(categories, $selectedCategory));
    let categoryEntries = $derived(grouped.get(category) ?? []);
    let results = $derived(terms.length ? filterSettings(all, query, $t) : categoryEntries);
    let generalGroups = $derived(desktopGeneralGroups(categoryEntries));
    $effect(() => {
        // Reset the scroll position for navigation, not for individual preference updates.
        void $selectedCategory;
        void query;
        if (body) body.scrollTop = 0;
    });
    let canReset = $derived(
        categoryEntries.some(({ overridden }) => overridden) &&
            !categoryEntries.some(({ schema }) => settingPending(schema))
    );
    const categoryLabel = (category: string) => {
        if (category === "plugins") return $t("plugins.title");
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

{#snippet highlight(text: string)}
    {#each highlightSettingMatch(text, terms) as part}
        {#if part.match}<mark class="bg-selection text-selection-foreground rounded-sm">
                {part.text}
            </mark>{:else}{part.text}{/if}
    {/each}
{/snippet}

{#snippet settingRow(entry: Setting)}
    {@const { schema, value, overridden } = entry}
    {@const busy = settingPending(schema)}
    {@const descriptionID = schema.id + "-description"}
    <SettingsRow>
        <div class="space-y-1">
            {#if terms.length}
                <p class="text-muted-foreground text-xs">{@render highlight(categoryLabel(schema.category))}</p>
            {/if}
            <label id={schema.id + "-label"} for={schema.id} class="text-sm font-medium">
                {@render highlight($t(schema.label))}
            </label>
            <div id={descriptionID} class="text-muted-foreground text-xs">
                {#if schema.description}<p>{@render highlight($t(schema.description))}</p>{/if}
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

<Dialog.Root bind:open={$settingsOpen}>
    <ModalDialog
        size="lg"
        title={$t(category === "plugins" && !terms.length ? "plugins.title" : "tab.settings")}
        closeLabel={$t("workbench.layout.close", $t(category === "plugins" && !terms.length ? "plugins.title" : "tab.settings"))}
        onCloseAutoFocus={settingsFocus.restore}
        onOpenAutoFocus={(event) => {
            if (!search) return;
            event.preventDefault();
            search.focus({ preventScroll: true });
        }}
        class="@container/settings h-[min(40rem,calc(100dvh-2rem))]"
    >
        <Dialog.Description class="sr-only">{$t("settings.description")}</Dialog.Description>
        <div class="flex min-h-0 flex-1 flex-col @xl/settings:flex-row">
            <nav
                use:horizontalScroll
                aria-label={$t("settings.categories")}
                class="bg-sidebar flex shrink-0 scrollbar-thin gap-1 overflow-x-auto border-b p-1.5 @xl/settings:w-44 @xl/settings:flex-col @xl/settings:overflow-y-auto @xl/settings:border-e @xl/settings:border-b-0"
            >
                {#each categories as item (item)}
                    {@const Icon = categoryIcons[item] ?? Settings}
                    {@const active = !page && item === category && !terms.length}
                    <Button
                        variant="ghost"
                        size="xs"
                        class={["max-w-full justify-start", active && "bg-selection text-selection-foreground"]}
                        title={categoryLabel(item)}
                        aria-current={active ? "page" : undefined}
                        onclick={() => {
                            selectCategory(item);
                            query = "";
                        }}
                    >
                        <Icon />
                        <span class="truncate">{categoryLabel(item)}</span>
                    </Button>
                {/each}
                {#if $pages.length}
                    <span class="text-muted-foreground shrink-0 self-center px-2 pt-3 pb-1 text-xs font-medium @xl/settings:self-start">
                        {$t("settings.pluginPages")}
                    </span>
                    {#each $pages as item (item.id)}
                        {@const Icon = item.icon ?? Puzzle}
                        <Button
                            variant="ghost"
                            size="xs"
                            class={[
                                "max-w-full justify-start",
                                page?.id === item.id && !terms.length && "bg-selection text-selection-foreground",
                            ]}
                            aria-current={page?.id === item.id && !terms.length ? "page" : undefined}
                            title={$t(item.title)}
                            onclick={() => {
                                selectCategory(item.id);
                                query = "";
                            }}
                        >
                            <Icon />
                            <span class="truncate">{$t(item.title)}</span>
                        </Button>
                    {/each}
                {/if}
            </nav>
            <section class="flex min-h-0 min-w-0 flex-1 flex-col">
                <div class="shrink-0 border-b px-4 py-2.5">
                    <SearchInput
                        bind:ref={search}
                        value={query}
                        label={$t("settings.search")}
                        clearLabel={$t("settings.clearSearch")}
                        maxlength={256}
                        class="h-8"
                        change={(value) => query = value}
                    />
                </div>
                <header class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b px-4 py-2.5">
                    <div class="min-w-0 flex-1">
                        <div class="flex flex-wrap items-baseline gap-2">
                            <h2 class="text-sm font-semibold">{terms.length ? $t("settings.results") : page ? $t(page.title) : categoryLabel(category)}</h2>
                            {#if terms.length}<span class="text-muted-foreground text-xs tabular-nums" role="status">{$t("settings.resultCount", results.length + pageResults.length)}</span>{/if}
                        </div>
                        {#if !terms.length && page?.description && $t(page.description)}
                            <p class="text-muted-foreground mt-1 text-xs">{$t(page.description)}</p>
                        {/if}
                    </div>
                    {#if !terms.length && !page && category !== "plugins" && $settings.status === "ready"}
                        <Button size="xs" variant="ghost" disabled={!canReset} onclick={() => { resetFailed = false; confirmation = category; }}>
                            <RotateCcw />{$t("settings.resetCategory")}
                        </Button>
                    {/if}
                </header>
                {#if !terms.length && page}
                    {#key page}
                        {#key $selectedSection}
                            <div class="flex min-h-0 flex-1 flex-col">
                                <ContributionContent entry={page} props={{ section: $selectedSection }} />
                            </div>
                        {/key}
                    {/key}
                {:else if !terms.length && category === "plugins"}
                    {#if $management}
                        {@const Management = $management}
                        <Management />
                    {/if}
                {:else}
                    <SettingsContent bind:ref={body}>
                        {#each pageResults as item (item.id)}
                            <Button
                                variant="ghost"
                                class="w-full justify-start border-b"
                                onclick={() => {
                                    selectCategory(item.id);
                                    query = "";
                                }}
                            >
                                {@render highlight($t(item.title))}
                                <span class="text-muted-foreground truncate">{$t(item.pluginName)}</span>
                            </Button>
                        {/each}
                        {#if $settings.status === "loading"}
                            <LoadingState class="py-2" message={$t("system.loading")} />
                        {:else if $settings.status === "error"}
                            <ErrorState class="py-2" message={$t($settings.error)} />
                        {:else}
                            {#if !terms.length && category === "general"}
                                {#each generalGroups as group (group.title)}
                                    <SettingsGroup title={$t(group.title)}>
                                        {#each group.entries as entry (entry.schema.id)}
                                            {@render settingRow(entry)}
                                        {/each}
                                    </SettingsGroup>
                                {/each}
                            {:else}
                                {#each results as entry (entry.schema.id)}
                                    {@render settingRow(entry)}
                                {:else}
                                    {#if !pageResults.length}<EmptyState class="py-3" message={$t("settings.empty")} />{/if}
                                {/each}
                            {/if}
                        {/if}
                    </SettingsContent>
                {/if}
            </section>
        </div>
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
