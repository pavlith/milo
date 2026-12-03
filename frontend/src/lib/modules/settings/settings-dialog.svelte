<script lang="ts">
    import ContributionContent from "$lib/components/contribution-content.svelte";
    import type { SettingsPage } from "$lib/contributions";
    import type { Readable } from "svelte/store";
    import { horizontalScroll } from "$lib/components/horizontal-scroll";
    import * as AlertDialog from "$lib/components/ui/alert-dialog";
    import { Button } from "$lib/components/ui/button";
    import * as Dialog from "$lib/components/ui/dialog";
    import { Input } from "$lib/components/ui/input";
    import { Switch } from "$lib/components/ui/switch";
    import { t } from "$lib/i18n";
    import { PanelsTopLeft, Puzzle, RotateCcw, Search, Settings, SunMoon } from "@lucide/svelte";
    import { onDestroy } from "svelte";
    import {
        availableSettingsCategory,
        filterSettings,
        filterSettingsPages,
        highlightSettingMatch,
        settingsSearchTerms,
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
        extensions: Puzzle,
    };
    let query = $state("");
    let search = $state<HTMLInputElement | null>(null);
    let confirmation = $state<string>();
    let error = $state("");
    $effect(() => {
        if (!$settingsOpen) {
            query = "";
            confirmation = undefined;
            error = "";
        }
    });
    let terms = $derived(settingsSearchTerms(query));
    let all = $derived($settings.status === "ready" ? ($settings.value.entries ?? []) : []);
    let categories = $derived([...new Set(all.map(({ schema }) => schema.category)), "extensions"]);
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
    let categoryEntries = $derived(all.filter(({ schema }) => schema.category === category));
    let results = $derived(terms.length ? filterSettings(all, query, $t) : categoryEntries);
    let canReset = $derived(
        categoryEntries.some(({ overridden }) => overridden) &&
            !categoryEntries.some(({ schema }) => settingPending(schema))
    );
    const categoryLabel = (category: string) => {
        if (category === "extensions") return $t("extensions.title");
        const key = "settings.category." + category;
        const label = $t(key);
        return label === key ? category : label;
    };
    const choiceLabel = (value: string) => {
        const key = "settings.option." + value;
        const label = $t(key);
        return label === key ? value : label;
    };

    async function change(run: () => PromiseLike<unknown> | undefined) {
        error = "";
        try {
            await run();
        } catch (cause) {
            error = String(cause);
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

<Dialog.Root bind:open={$settingsOpen}>
    <Dialog.Content
        showCloseButton={false}
        onCloseAutoFocus={settingsFocus.restore}
        onOpenAutoFocus={(event) => {
            if (!search) return;
            event.preventDefault();
            search.focus({ preventScroll: true });
        }}
        class="@container/settings flex h-[min(40rem,calc(100dvh-2rem))] max-w-[min(60rem,calc(100vw-2rem))] flex-col gap-0 overflow-hidden rounded-lg p-0 sm:max-w-[min(60rem,calc(100vw-2rem))]"
    >
        <Dialog.Description class="sr-only">{$t("settings.description")}</Dialog.Description>
        <header class="flex h-11 shrink-0 items-center justify-between gap-2 border-b px-3">
            <Dialog.Title class="text-sm font-semibold">{$t("tab.settings")}</Dialog.Title>
            <Dialog.Close label={$t("workbench.layout.close", $t("tab.settings"))} />
        </header>
        <div class="flex min-h-0 flex-1 flex-col @xl/settings:flex-row">
            <nav
                use:horizontalScroll
                aria-label={$t("settings.categories")}
                class="bg-sidebar flex shrink-0 scrollbar-thin gap-1 overflow-x-auto border-b p-1.5 @xl/settings:w-40 @xl/settings:flex-col @xl/settings:overflow-y-auto @xl/settings:border-e @xl/settings:border-b-0"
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
                    <span class="text-muted-foreground shrink-0 self-center px-2 text-xs @xl/settings:self-start">
                        {$t("settings.extensionPages")}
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
                <div class="shrink-0 border-b px-3 py-2">
                    <div class="relative">
                        <Search
                            class="text-muted-foreground pointer-events-none absolute start-2 top-1/2 size-4 -translate-y-1/2"
                        />
                        <Input
                            bind:ref={search}
                            bind:value={query}
                            type="search"
                            class="h-8 ps-8"
                            aria-label={$t("settings.search")}
                            placeholder={$t("settings.search")}
                        />
                    </div>
                </div>
                {#if !terms.length && page}
                    {#key page}
                        {#key $selectedSection}
                            <div class="flex min-h-0 flex-1 flex-col">
                                {#if page.description && $t(page.description)}
                                    <p class="text-muted-foreground px-3 py-2 text-xs">{$t(page.description)}</p>
                                {/if}
                                <ContributionContent entry={page} props={{ section: $selectedSection }} />
                            </div>
                        {/key}
                    {/key}
                {:else if !terms.length && category === "extensions"}
                    {#if $management}
                        {@const Management = $management}
                        <Management />
                    {/if}
                {:else}
                    <div class="min-h-0 flex-1 scrollbar-thin overflow-auto px-3 text-xs">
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
                                <span class="text-muted-foreground truncate">{$t(item.extensionName)}</span>
                            </Button>
                        {/each}
                        {#if $settings.status === "loading"}
                            <p class="py-2" role="status">{$t("system.loading")}</p>
                        {:else if $settings.status === "error"}
                            <p role="alert" class="text-destructive py-2">{$t($settings.error)}</p>
                        {:else}
                            {#if error}<p role="alert" class="text-destructive py-2 wrap-anywhere" title={error}>{$t("settings.saveError")}</p>{/if}
                            <div class="flex min-h-9 flex-wrap items-center justify-between gap-x-2 border-b py-1">
                                <div class="flex items-baseline gap-2">
                                    <h2 class="text-sm font-semibold">
                                        {terms.length ? $t("settings.results") : categoryLabel(category)}
                                    </h2>
                                    <span class="text-muted-foreground tabular-nums" role="status">
                                        {$t("settings.resultCount", results.length + pageResults.length)}
                                    </span>
                                </div>
                                {#if !terms.length}
                                    <Button
                                        size="xs"
                                        variant="ghost"
                                        disabled={!canReset}
                                        onclick={() => (confirmation = category)}
                                    >
                                        <RotateCcw />
                                        {$t("settings.resetCategory")}
                                    </Button>
                                {/if}
                            </div>
                            {#each results as { schema, value, overridden } (schema.id)}
                                {@const busy = settingPending(schema)}
                                {@const descriptionID = schema.id + "-description"}
                                <div class="flex flex-wrap items-start gap-x-4 gap-y-2 border-b py-2.5 last:border-b-0">
                                    <div class="min-w-0 flex-[1_1_13rem] space-y-0.5 wrap-anywhere">
                                        {#if terms.length}
                                            <p class="text-muted-foreground">
                                                {@render highlight(categoryLabel(schema.category))}
                                                · {@render highlight(schema.id)}
                                            </p>
                                        {/if}
                                        <label for={schema.id} class="text-sm font-medium">
                                            {@render highlight($t(schema.label))}
                                        </label>
                                        <div id={descriptionID} class="text-muted-foreground">
                                            {#if schema.description}<p>
                                                    {@render highlight($t(schema.description))}
                                                </p>{/if}
                                            <p class="mt-1 flex flex-wrap items-center gap-x-2">
                                                {#if overridden}<span
                                                        class="bg-selection text-selection-foreground rounded-sm px-1"
                                                    >
                                                        {$t("settings.overridden")}
                                                    </span>{/if}
                                                <span>
                                                    {$t(
                                                        "settings.defaultValue",
                                                        schema.kind === "choice"
                                                            ? choiceLabel(schema.default.text ?? "")
                                                            : $t(
                                                                  schema.default.enabled
                                                                      ? "settings.enabled"
                                                                      : "settings.disabled"
                                                              )
                                                    )}
                                                </span>
                                            </p>
                                        </div>
                                    </div>
                                    <div class="ms-auto flex items-center gap-1">
                                        {#if schema.kind === "choice"}
                                            <select
                                                id={schema.id}
                                                aria-describedby={descriptionID}
                                                disabled={busy}
                                                class="ui-focus border-input bg-background h-7 w-28 max-w-full rounded border px-1.5 text-xs disabled:opacity-50"
                                                value={value.text}
                                                onchange={(event) => {
                                                    const select = event.currentTarget;
                                                    const text = select.value;
                                                    select.value = value.text ?? "";
                                                    if (text !== value.text)
                                                        void change(() =>
                                                            updateSetting(schema, (api) => api.Set(schema.id, { text }))
                                                        );
                                                }}
                                            >
                                                {#each schema.options ?? [] as option (option)}
                                                    <option value={option}>{choiceLabel(option)}</option>
                                                {/each}
                                            </select>
                                        {:else}
                                            <Switch
                                                id={schema.id}
                                                aria-describedby={descriptionID}
                                                disabled={busy}
                                                bind:checked={
                                                    () => value.enabled ?? false,
                                                    (enabled) => {
                                                        if (enabled !== value.enabled)
                                                            void change(() =>
                                                                updateSetting(schema, (api) =>
                                                                    api.Set(schema.id, { enabled })
                                                                )
                                                            );
                                                    }
                                                }
                                            />
                                        {/if}
                                        <Button
                                            size="icon-xs"
                                            variant="ghost"
                                            disabled={!overridden || busy}
                                            title={$t("settings.resetNamed", $t(schema.label))}
                                            aria-label={$t("settings.resetNamed", $t(schema.label))}
                                            onclick={() =>
                                                void change(() => updateSetting(schema, (api) => api.Reset(schema.id)))}
                                        >
                                            <RotateCcw />
                                        </Button>
                                    </div>
                                </div>
                            {:else}
                                {#if !pageResults.length}<p class="text-muted-foreground py-3">
                                        {$t("settings.empty")}
                                    </p>{/if}
                            {/each}
                        {/if}
                    </div>
                {/if}
            </section>
        </div>
        <AlertDialog.Root
            open={confirmation !== undefined}
            onOpenChange={(open) => {
                if (!open) confirmation = undefined;
            }}
        >
            {#if confirmation}
                {@const target = confirmation}
                <AlertDialog.Content>
                    <AlertDialog.Header>
                        <AlertDialog.Title>{$t("settings.resetCategory")}</AlertDialog.Title>
                        <AlertDialog.Description>
                            {$t("settings.confirm", categoryLabel(target))}
                        </AlertDialog.Description>
                    </AlertDialog.Header>
                    <AlertDialog.Footer>
                        <AlertDialog.Cancel>{$t("system.cancel")}</AlertDialog.Cancel>
                        <AlertDialog.Action
                            onclick={() => {
                                const category = target;
                                confirmation = undefined;
                                void change(() =>
                                    resetSettingsCategory(
                                        category,
                                        all.filter(({ schema }) => schema.category === category)
                                    )
                                );
                            }}
                        >
                            {$t("settings.reset")}
                        </AlertDialog.Action>
                    </AlertDialog.Footer>
                </AlertDialog.Content>
            {/if}
        </AlertDialog.Root>
    </Dialog.Content>
</Dialog.Root>
