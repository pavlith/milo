<script lang="ts">
    import { Select } from "@milo-platform/ui/select";
    import * as AlertDialog from "@milo-platform/ui/alert-dialog";
    import { Button } from "@milo-platform/ui/button";
    import {
        DropdownMenu,
        DropdownMenuContent,
        DropdownMenuItem,
        DropdownMenuTrigger,
    } from "@milo-platform/ui/dropdown-menu";
    import { Input } from "@milo-platform/ui/input";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import { FormField } from "@milo-platform/ui/form-field";
    import { SettingsContent, SettingsGroup, SettingsRow } from "@milo-platform/ui/settings";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { t } from "$lib/i18n";
    import { pluginName, pluginText } from "$lib/modules/plugins/localization";
    import type { SettingsPage } from "@pavlith/ide/runtime/contributions";
    import { Ellipsis, FolderOpen, Settings } from "@lucide/svelte";
    import { nativePlugins } from "$lib/platform/desktop/services";
    import { SvelteMap } from "svelte/reactivity";
    import type { Readable } from "svelte/store";
    import type { Package } from "../../../../bindings/github.com/pavlith/milo/services/plugins/models";
    import { pluginStates, filterPlugins } from "./catalog";

    let {
        entries,
        listError,
        busy,
        installKey,
        install,
        uninstall,
        activate,
        deactivate,
        pages,
        openSettings,
    }: {
        entries: Readable<readonly Package[] | undefined>;
        listError: Readable<string>;
        busy: ReadonlySet<string>;
        installKey: string;
        install: (directory: string) => Promise<void>;
        uninstall: (id: string) => Promise<void>;
        activate: (id: string) => Promise<void>;
        deactivate: (id: string) => Promise<void>;
        pages: Readable<readonly SettingsPage[]>;
        openSettings: (id: string) => void;
    } = $props();

    let directory = $state("");
    let choosing = $state(false);
    let query = $state("");
    let stateFilter = $state("");
    let removal = $state<Package>();
    let removing = $state(false);
    const errors = new SvelteMap<string, string>();
    let installing = $derived(busy.has(installKey));
    let results = $derived(filterPlugins($entries ?? [], query, stateFilter, $t));

    async function perform(key: string, run: () => Promise<void>) {
        if (busy.has(key)) return false;
        errors.delete(key);
        try {
            await run();
            return true;
        } catch (cause) {
            errors.set(key, String(cause));
            return false;
        }
    }

    async function remove(target: Package) {
        if (removing) return;
        removing = true;
        try {
            if (await perform(target.id, () => uninstall(target.id))) removal = undefined;
        } finally {
            removing = false;
        }
    }

    async function chooseDirectory() {
        if (choosing || installing) return;
        choosing = true;
        errors.delete(installKey);
        try {
            const selected = await nativePlugins.chooseDirectory($t("plugins.browse"));
            if (selected) directory = selected;
        } catch {
            errors.set(installKey, "plugins.browseFailed");
        } finally {
            choosing = false;
        }
    }
</script>

<SettingsContent>
    <SettingsGroup title={$t("plugins.installLocal")} description={$t("plugins.trust")}>
        <form class="flex flex-wrap items-end gap-2"
            onsubmit={(event) => {
                event.preventDefault();
                const path = directory.trim();
                if (path && !choosing)
                    void perform(installKey, async () => {
                        await install(path);
                        directory = "";
                    });
            }}>
            <div class="min-w-0 flex-[1_1_12rem]">
                <FormField label={$t("plugins.directory")} required disabled={installing}>
                    {#snippet children(control)}
                        <Input {...control} bind:value={directory} placeholder="/path/to/plugin" />
                    {/snippet}
                </FormField>
            </div>
            <Button variant="outline" loading={choosing} disabled={installing} onclick={chooseDirectory}>
                <FolderOpen />{$t("plugins.browse")}
            </Button>
            <Button type="submit" loading={installing} disabled={choosing || !directory.trim()}>
                {$t(installing ? "plugins.installing" : "plugins.install")}
            </Button>
        </form>
        {#if errors.has(installKey)}
            <ErrorState message={$t(errors.get(installKey) === "plugins.browseFailed" ? "plugins.browseFailed" : "plugins.operationFailed")} />
        {/if}
    </SettingsGroup>
    <SettingsGroup title={$t("plugins.installed")}>
        <div class="flex flex-wrap items-center gap-2">
            <div class="min-w-0 flex-[1_1_12rem]">
                <SearchInput value={query} label={$t("plugins.search")} clearLabel={$t("plugins.clearSearch")}
                    maxlength={256} change={(value) => query = value} />
            </div>
            <Select bind:value={stateFilter} aria-label={$t("plugins.filterState")} class="milo-settings-select">
                <option value="">{$t("plugins.allStates")}</option>
                {#each pluginStates as option (option)}
                    <option value={option}>{$t("plugins.state." + option)}</option>
                {/each}
            </Select>
        </div>
        {#if $listError}<ErrorState message={$t("plugins.listFailed")} />{/if}
        {#if results.length}
            <ul class="min-w-0 divide-y">
                {#each results as item (item.id)}
                    {@const updating = busy.has(item.id) || item.state === "activating"}
                    {@const description = $t(pluginText(item.dictionaries, item.manifest.descriptionKey, item.manifest.description))}
                    {@const name = $t(pluginName(item)) || item.id}
                    {@const settingsPages = $pages.filter((page) => page.owner === item.id)}
                    <li>
                        <SettingsRow>
                            <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
                                <h3 class="text-sm font-semibold wrap-anywhere">{name}</h3>
                                <span class={["rounded-sm px-1.5 py-0.5 text-xs",
                                    item.state === "active" ? "bg-muted text-foreground"
                                    : item.state === "failed" || item.state === "incompatible"
                                        ? "bg-destructive/10 text-destructive" : "bg-muted text-muted-foreground"]}>
                                    {$t(updating ? "plugins.updating" : "plugins.state." + item.state)}
                                </span>
                                {#if item.manifest.version}<span class="text-muted-foreground text-xs">v{item.manifest.version}</span>{/if}
                            </div>
                            {#if description}<p class="text-muted-foreground text-xs">{description}</p>{/if}
                            {#if item.diagnostic}<InlineStatus tone="error" class="my-1 text-xs" message={item.diagnostic} />{/if}
                            {#if errors.has(item.id)}
                                <InlineStatus tone="error" class="my-1 text-xs" message={$t("plugins.operationFailed")} />
                            {/if}
                            {#if item.manifest.apiVersion}
                                <details class="text-muted-foreground mt-2 text-xs">
                                    <summary class="ui-focus hover:text-foreground w-fit cursor-pointer">{$t("plugins.details")}</summary>
                                    <p class="mt-1 wrap-anywhere">{item.id} · {$t("plugins.apiVersion", item.manifest.apiVersion)}</p>
                                    <dl class="mt-1 grid grid-cols-[auto_minmax(0,1fr)] gap-x-2 gap-y-1">
                                        <dt>{$t("plugins.entrypoints")}</dt>
                                        <dd class="wrap-anywhere">
                                            {#if item.manifest.entrypoints.host}<p>{item.manifest.entrypoints.host}</p>{/if}
                                            {#if item.manifest.entrypoints.frontend}<p>{item.manifest.entrypoints.frontend}</p>{/if}
                                            {#each Object.entries(item.manifest.entrypoints.backend ?? {}) as [platform, path] (platform)}
                                                <p>{platform} · {path}</p>
                                            {/each}
                                        </dd>
                                        <dt>{$t("plugins.permissions")}</dt>
                                        <dd>
                                            {#if item.manifest.permissions?.length}
                                                <ul class="flex flex-wrap gap-1">
                                                    {#each item.manifest.permissions as permission}
                                                        <li class="bg-muted rounded-sm px-1 font-mono wrap-anywhere">{permission}</li>
                                                    {/each}
                                                </ul>
                                            {:else}{$t("plugins.none")}{/if}
                                        </dd>
                                    </dl>
                                </details>
                            {/if}
                            {#snippet actions()}
                                {#if item.state === "active"}
                                    {#each settingsPages as page (page.id)}
                                        <Button variant="outline" disabled={updating} onclick={() => openSettings(page.id)} title={$t(page.title)}>
                                            <Settings />{settingsPages.length === 1 ? $t("tab.settings") : $t(page.title)}
                                        </Button>
                                    {/each}
                                    <Button variant="outline" disabled={updating} onclick={() => perform(item.id, () => deactivate(item.id))}>
                                        {$t("plugins.deactivate")}
                                    </Button>
                                {:else if item.state !== "incompatible"}
                                    <Button variant="outline" disabled={updating} onclick={() => perform(item.id, () => activate(item.id))}>
                                        {$t(item.state === "failed" ? "plugins.retry" : "plugins.activate")}
                                    </Button>
                                {/if}
                                <DropdownMenu>
                                    <DropdownMenuTrigger>
                                        {#snippet child({ props })}
                                            <Button {...props} size="icon" variant="ghost" disabled={updating || item.state === "active"}
                                                aria-label={$t("plugins.moreNamed", name)}>
                                                <Ellipsis />
                                            </Button>
                                        {/snippet}
                                    </DropdownMenuTrigger>
                                    <DropdownMenuContent align="end">
                                        <DropdownMenuItem variant="destructive" onSelect={() => { errors.delete(item.id); removal = item; }}>
                                            {$t("plugins.uninstall")}
                                        </DropdownMenuItem>
                                    </DropdownMenuContent>
                                </DropdownMenu>
                            {/snippet}
                        </SettingsRow>
                    </li>
                {/each}
            </ul>
        {:else if !$listError}
            {#if !$entries}<LoadingState message={$t("system.loading")} />
            {:else}<EmptyState message={$t($entries.length ? "plugins.noMatches" : "plugins.empty")} />{/if}
        {/if}
    </SettingsGroup>
    <AlertDialog.Root open={removal !== undefined} onOpenChange={(open) => {
        if (!open && !removing) removal = undefined;
    }}>
        {#if removal}
            {@const target = removal}
            <AlertDialog.Content onEscapeKeydown={(event) => { if (removing) event.preventDefault(); }}>
                <AlertDialog.Header>
                    <AlertDialog.Title>{$t("plugins.uninstallNamed", $t(pluginName(target)) || target.id)}</AlertDialog.Title>
                    <AlertDialog.Description>{$t("plugins.uninstallConfirm")}</AlertDialog.Description>
                </AlertDialog.Header>
                {#if errors.has(target.id)}<ErrorState message={$t("plugins.operationFailed")} />{/if}
                <AlertDialog.Footer>
                    <AlertDialog.Cancel disabled={removing}>{$t("system.cancel")}</AlertDialog.Cancel>
                    <Button variant="destructive" loading={removing} onclick={() => void remove(target)}>{$t("plugins.uninstall")}</Button>
                </AlertDialog.Footer>
            </AlertDialog.Content>
        {/if}
    </AlertDialog.Root>
</SettingsContent>
