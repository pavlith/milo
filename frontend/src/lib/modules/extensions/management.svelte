<script lang="ts">
    import * as AlertDialog from "$lib/components/ui/alert-dialog";
    import { Button } from "$lib/components/ui/button";
    import * as Dialog from "$lib/components/ui/dialog";
    import {
        DropdownMenu,
        DropdownMenuContent,
        DropdownMenuItem,
        DropdownMenuTrigger,
    } from "$lib/components/ui/dropdown-menu";
    import { Input } from "$lib/components/ui/input";
    import { t } from "$lib/i18n";
    import { Ellipsis, FolderOpen } from "@lucide/svelte";
    import { Dialogs } from "@wailsio/runtime";
    import { SvelteMap } from "svelte/reactivity";
    import type { Readable, Writable } from "svelte/store";
    import type { Package } from "../../../../bindings/github.com/pavlith/milo/modules/extensions/models";
    import { extensionStates, filterExtensions } from "./catalog";

    let {
        open,
        restoreFocus,
        entries,
        listError,
        busy,
        installKey,
        install,
        uninstall,
        activate,
        deactivate,
    }: {
        open: Writable<boolean>;
        restoreFocus: (event: Event) => void;
        entries: Readable<readonly Package[] | undefined>;
        listError: Readable<string>;
        busy: ReadonlySet<string>;
        installKey: string;
        install: (directory: string) => Promise<void>;
        uninstall: (id: string) => Promise<void>;
        activate: (id: string) => Promise<void>;
        deactivate: (id: string) => Promise<void>;
    } = $props();

    let directory = $state("");
    let pathInput = $state<HTMLInputElement | null>(null);
    let choosing = $state(false);
    let query = $state("");
    let stateFilter = $state("");
    let removal = $state<Package>();
    const errors = new SvelteMap<string, string>();
    let installing = $derived(busy.has(installKey));
    let results = $derived(filterExtensions($entries ?? [], query, stateFilter));

    async function perform(key: string, run: () => Promise<void>) {
        if (busy.has(key)) return;
        errors.delete(key);
        try {
            await run();
        } catch (cause) {
            errors.set(key, String(cause));
        }
    }

    async function chooseDirectory() {
        if (choosing || installing) return;
        choosing = true;
        errors.delete(installKey);
        try {
            const selected = await Dialogs.OpenFile({
                Title: $t("extensions.browse"),
                CanChooseDirectories: true,
                CanChooseFiles: false,
                AllowsMultipleSelection: false,
            });
            if (selected) directory = selected;
        } catch {
            errors.set(installKey, $t("extensions.browseFailed"));
        } finally {
            choosing = false;
        }
    }
</script>

<Dialog.Root bind:open={$open}>
    <Dialog.Content
        showCloseButton={false}
        onCloseAutoFocus={restoreFocus}
        onOpenAutoFocus={(event) => {
            if (!pathInput) return;
            event.preventDefault();
            pathInput.focus({ preventScroll: true });
        }}
        class="flex max-h-[calc(100dvh-2rem)] flex-col gap-0 overflow-hidden p-0 sm:max-w-2xl"
    >
        <Dialog.Header class="gap-1 border-b px-3 py-2.5">
            <div class="flex items-center justify-between gap-2">
                <Dialog.Title class="text-sm">{$t("extensions.title")}</Dialog.Title>
                <Dialog.Close label={$t("workbench.layout.close", $t("extensions.title"))} />
            </div>
            <Dialog.Description class="text-xs">{$t("extensions.trust")}</Dialog.Description>
        </Dialog.Header>
        <form
            class="flex shrink-0 flex-wrap items-end gap-1.5 border-b p-3"
            onsubmit={(event) => {
                event.preventDefault();
                const path = directory.trim();
                if (path && !choosing)
                    void perform(installKey, async () => {
                        await install(path);
                        directory = "";
                    });
            }}
        >
            <label class="min-w-0 flex-[1_1_12rem] space-y-0.5 text-xs">
                <span>{$t("extensions.directory")}</span>
                <Input
                    bind:ref={pathInput}
                    bind:value={directory}
                    disabled={installing}
                    class="h-7"
                    placeholder="/path/to/extension"
                    required
                />
            </label>
            <Button size="sm" variant="outline" disabled={choosing || installing} onclick={chooseDirectory}>
                <FolderOpen />
                {$t("extensions.browse")}
            </Button>
            <Button size="sm" type="submit" disabled={installing || choosing || !directory.trim()}>
                {$t(installing ? "extensions.installing" : "extensions.install")}
            </Button>
            {#if errors.has(installKey)}
                <p class="text-destructive w-full text-xs wrap-anywhere" role="alert">{errors.get(installKey)}</p>
            {/if}
        </form>
        <div class="flex shrink-0 flex-wrap gap-2 border-b px-3 py-2">
            <Input
                bind:value={query}
                type="search"
                class="h-7 min-w-24 flex-1 text-xs"
                aria-label={$t("extensions.search")}
                placeholder={$t("extensions.search")}
            />
            <select
                bind:value={stateFilter}
                aria-label={$t("extensions.filterState")}
                class="ui-focus border-input bg-background h-7 rounded border px-1.5 text-xs"
            >
                <option value="">{$t("extensions.allStates")}</option>
                {#each extensionStates as option (option)}
                    <option value={option}>{$t("extensions.state." + option)}</option>
                {/each}
            </select>
        </div>
        {#if $listError}<p class="text-destructive px-3 py-2 text-xs wrap-anywhere" role="alert">{$listError}</p>{/if}
        <ul class="min-h-0 scrollbar-thin divide-y overflow-auto px-3">
            {#each results as item (item.id)}
                {@const updating = busy.has(item.id) || item.state === "activating"}
                {@const name = item.manifest.name || item.id}
                <li class="py-2.5">
                    <div class="flex flex-wrap items-start gap-2">
                        <div class="min-w-0 flex-[1_1_13rem]">
                            <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
                                <h3 class="text-sm font-semibold wrap-anywhere">{name}</h3>
                                <span
                                    class={[
                                        "rounded-sm px-1.5 py-0.5 text-xs",
                                        item.state === "active"
                                            ? "bg-selection text-selection-foreground"
                                            : item.state === "failed" || item.state === "incompatible"
                                              ? "bg-destructive/10 text-destructive"
                                              : "bg-muted text-muted-foreground",
                                    ]}
                                >
                                    {$t(updating ? "extensions.updating" : "extensions.state." + item.state)}
                                </span>
                            </div>
                            <div class="text-muted-foreground flex flex-wrap gap-x-2 text-xs wrap-anywhere">
                                <span>{item.id}</span>
                                {#if item.manifest.version}<span>v{item.manifest.version}</span>{/if}
                                {#if item.manifest.apiVersion}<span>
                                        {$t("extensions.apiVersion", item.manifest.apiVersion)}
                                    </span>{/if}
                            </div>
                        </div>
                        <div class="ms-auto flex items-center gap-1">
                            {#if item.state === "active"}
                                <Button
                                    size="xs"
                                    variant="outline"
                                    disabled={updating}
                                    onclick={() => perform(item.id, () => deactivate(item.id))}
                                >
                                    {$t("extensions.deactivate")}
                                </Button>
                            {:else if item.state !== "incompatible" && item.state !== "activating"}
                                <Button
                                    size="xs"
                                    variant="outline"
                                    disabled={updating}
                                    onclick={() => perform(item.id, () => activate(item.id))}
                                >
                                    {$t(item.state === "failed" ? "extensions.retry" : "extensions.activate")}
                                </Button>
                            {/if}
                            <DropdownMenu>
                                <DropdownMenuTrigger>
                                    {#snippet child({ props })}
                                        <Button
                                            {...props}
                                            size="icon-xs"
                                            variant="ghost"
                                            disabled={updating || item.state === "active"}
                                            aria-label={$t("extensions.moreNamed", name)}
                                        >
                                            <Ellipsis />
                                        </Button>
                                    {/snippet}
                                </DropdownMenuTrigger>
                                <DropdownMenuContent align="end">
                                    <DropdownMenuItem variant="destructive" onSelect={() => (removal = item)}>
                                        {$t("extensions.uninstall")}
                                    </DropdownMenuItem>
                                </DropdownMenuContent>
                            </DropdownMenu>
                        </div>
                    </div>
                    {#if item.diagnostic}<p class="text-destructive my-1 text-xs wrap-anywhere">
                            {item.diagnostic}
                        </p>{/if}
                    {#if errors.has(item.id)}
                        <p class="text-destructive my-1 text-xs wrap-anywhere" role="alert">{errors.get(item.id)}</p>
                    {/if}
                    {#if item.manifest.apiVersion}
                        <details class="text-muted-foreground mt-1 text-xs">
                            <summary class="ui-focus hover:text-foreground w-fit cursor-pointer">
                                {$t("extensions.details")}
                            </summary>
                            <dl class="mt-1 grid grid-cols-[auto_minmax(0,1fr)] gap-x-2 gap-y-1">
                                <dt>{$t("extensions.entrypoints")}</dt>
                                <dd class="wrap-anywhere">
                                    {#if item.manifest.entrypoints.frontend}<p>
                                            {item.manifest.entrypoints.frontend}
                                        </p>{/if}
                                    {#each Object.entries(item.manifest.entrypoints.backend ?? {}) as [platform, path] (platform)}
                                        <p>{platform} · {path}</p>
                                    {/each}
                                </dd>
                                <dt>{$t("extensions.permissions")}</dt>
                                <dd>
                                    {#if item.manifest.permissions?.length}
                                        <ul class="flex flex-wrap gap-1">
                                            {#each item.manifest.permissions as permission}
                                                <li class="bg-muted rounded-sm px-1 font-mono wrap-anywhere">
                                                    {permission}
                                                </li>
                                            {/each}
                                        </ul>
                                    {:else}
                                        {$t("extensions.none")}
                                    {/if}
                                </dd>
                            </dl>
                        </details>
                    {/if}
                </li>
            {:else}
                {#if !$listError}<li class="text-muted-foreground py-3 text-xs" role="status">
                        {$t(
                            !$entries ? "system.loading" : $entries.length ? "extensions.noMatches" : "extensions.empty"
                        )}
                    </li>{/if}
            {/each}
        </ul>
        <AlertDialog.Root
            open={removal !== undefined}
            onOpenChange={(open) => {
                if (!open) removal = undefined;
            }}
        >
            {#if removal}
                {@const target = removal}
                <AlertDialog.Content>
                    <AlertDialog.Header>
                        <AlertDialog.Title>
                            {$t("extensions.uninstallNamed", target.manifest.name || target.id)}
                        </AlertDialog.Title>
                        <AlertDialog.Description>{$t("extensions.uninstallConfirm")}</AlertDialog.Description>
                    </AlertDialog.Header>
                    <AlertDialog.Footer>
                        <AlertDialog.Cancel>{$t("system.cancel")}</AlertDialog.Cancel>
                        <AlertDialog.Action
                            onclick={() => {
                                const id = target.id;
                                removal = undefined;
                                void perform(id, () => uninstall(id));
                            }}
                        >
                            {$t("extensions.uninstall")}
                        </AlertDialog.Action>
                    </AlertDialog.Footer>
                </AlertDialog.Content>
            {/if}
        </AlertDialog.Root>
    </Dialog.Content>
</Dialog.Root>
