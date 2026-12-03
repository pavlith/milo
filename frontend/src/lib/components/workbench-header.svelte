<script lang="ts" module>
    import { PanelBottom, PanelLeft, PanelRight } from "@lucide/svelte";

    export const paneIcons = { primary: PanelLeft, panel: PanelBottom, secondary: PanelRight };
</script>

<script lang="ts">
    import { Button } from "$lib/components/ui/button";
    import {
        DropdownMenu,
        DropdownMenuContent,
        DropdownMenuItem,
        DropdownMenuSeparator,
        DropdownMenuTrigger,
    } from "$lib/components/ui/dropdown-menu";
    import { DropdownMenu as MenuPrimitive } from "bits-ui";
    import * as Tooltip from "$lib/components/ui/tooltip";
    import { useActions } from "$lib/modules/action/context";
    import { actionIDs, paneAction } from "$lib/modules/action/ids";
    import { formatShortcut } from "$lib/modules/action/shortcuts";
    import { t } from "$lib/i18n";
    import type { HeaderAction } from "$lib/contributions";
    import type { ResizableRegion } from "$lib/state";
    import { layoutRegions } from "$lib/workbench-layout-actions";
    import { Check, Copy, Ellipsis, Focus, Minus, PanelsTopLeft, RotateCcw, Search, Square, X } from "@lucide/svelte";
    import { Events, Window } from "@wailsio/runtime";
    import type { Snippet } from "svelte";
    import mark from "./milo-mark.svg";

    interface Props {
        appName: string;
        customTitlebar: boolean;
        applicationMenu: Snippet;
        items: readonly HeaderAction[];
        isRegionOpen: (region: ResizableRegion) => boolean;
        isFocusMode: () => boolean;
    }

    let { appName, customTitlebar, applicationMenu, items, isRegionOpen, isFocusMode }: Props = $props();
    const actions = useActions();
    let searchBinding = $derived($actions.find(({ id }) => id === actionIDs.search)?.binding);
    let searchShortcut = $derived(searchBinding ? formatShortcut(searchBinding) : "");
    let header = $state<HTMLElement>();
    let maximized = $state(false);
    let headerWidth = $state(0);
    let inlineActions = $derived(headerWidth >= 960 ? items.filter((item) => item.icon).slice(0, 2) : []);
    let overflowActions = $derived(items.filter((item) => !inlineActions.includes(item)));
    const actionDisabled = (id: HeaderAction["action"], owner?: string) => {
        $actions;
        return actions.status(id, owner) !== "enabled";
    };

    const tooltip = Tooltip.createTether<string>();
    const report = (error: unknown) => console.error("Could not control the window", error);

    $effect(() => {
        const element = header;
        if (!customTitlebar || !element) return;
        let observed = false;
        let disposed = false;

        const offMaximize = Events.On(Events.Types.Common.WindowMaximise, () => {
            observed = true;
            maximized = true;
        });
        const offRestore = Events.On(Events.Types.Common.WindowUnMaximise, () => {
            observed = true;
            maximized = false;
        });
        void Window.IsMaximised()
            .then((value) => {
                if (!disposed && !observed) maximized = value;
            })
            .catch(report);

        const doubleClick = (event: MouseEvent) => {
            if (
                event.button === 0 &&
                event.target instanceof Element &&
                !event.target.closest("[data-header-control]")
            ) {
                void Window.ToggleMaximise().catch(report);
            }
        };
        element.addEventListener("dblclick", doubleClick);
        return () => {
            disposed = true;
            offMaximize();
            offRestore();
            element.removeEventListener("dblclick", doubleClick);
        };
    });
</script>

{#snippet control(
    label: string,
    Icon: HeaderAction["icon"],
    run: () => void,
    controls?: string,
    pressed?: boolean,
    disabled = false,
    destructive = false
)}
    <Tooltip.Trigger tether={tooltip} payload={label}>
        {#snippet child({ props })}
            <Button
                {...props}
                size="icon-xs"
                variant="ghost"
                aria-label={label}
                aria-controls={controls}
                aria-pressed={pressed}
                {disabled}
                class={[
                    "aria-pressed:bg-selection aria-pressed:text-selection-foreground",
                    Icon ? "size-7" : "h-7 w-auto px-2",
                    destructive && "hover:bg-destructive hover:text-destructive-foreground",
                ]}
                onclick={run}
            >
                {#if Icon}<Icon class="size-toolbar-icon" />{:else}<span>{label}</span>{/if}
            </Button>
        {/snippet}
    </Tooltip.Trigger>
{/snippet}

{#snippet layoutChoice(id: string, label: string, Icon: NonNullable<HeaderAction["icon"]>, checked: boolean)}
    {@const binding = $actions.find((action) => action.id === id)?.binding}
    <MenuPrimitive.CheckboxItem
        class="menu-row"
        {checked}
        disabled={actionDisabled({ id })}
        onSelect={() => void actions.invoke({ id })}
    >
        <span class="size-toolbar-icon grid shrink-0 place-items-center" aria-hidden="true">
            {#if checked}<Check />{/if}
        </span>
        <Icon />
        <span class="min-w-0 truncate" title={label}>{label}</span>
        {#if binding}
            <span class="text-muted-foreground ms-auto shrink-0 ps-4 text-xs whitespace-nowrap">
                {formatShortcut(binding)}
            </span>
        {/if}
    </MenuPrimitive.CheckboxItem>
{/snippet}

<Tooltip.Provider>
    <header
        bind:this={header}
        bind:clientWidth={headerWidth}
        data-region="header"
        class:frameless={customTitlebar}
        class="bg-sidebar h-workbench-header grid shrink-0 grid-cols-[auto_minmax(0,18rem)_auto] items-center justify-between gap-2 border-b px-2 select-none"
    >
        <div class="flex max-w-[40vw] min-w-0 items-center gap-1.5">
            <div class="bg-foreground grid size-5 shrink-0 place-items-center rounded-sm">
                <img src={mark} alt={appName} class="size-5 invert dark:invert-0" />
            </div>
            <div class="min-w-0 scrollbar-none overflow-x-auto" data-header-control>
                {@render applicationMenu()}
            </div>
        </div>
        <Tooltip.Trigger tether={tooltip} payload={`${$t("workbench.search")} (${searchShortcut})`}>
            {#snippet child({ props })}
                <Button
                    {...props}
                    data-header-control
                    variant="outline"
                    size="xs"
                    class="min-w-0 justify-center gap-2"
                    aria-label={$t("workbench.search")}
                    aria-haspopup="dialog"
                    data-command-center
                    onclick={() => void actions.invoke({ id: actionIDs.search })}
                >
                    <Search />
                    <span class="truncate">{$t("workbench.search")}</span>
                    <kbd class="text-muted-foreground hidden text-xs lg:inline">{searchShortcut}</kbd>
                </Button>
            {/snippet}
        </Tooltip.Trigger>
        <div class="flex items-center gap-0.5 justify-self-end" data-header-control>
            {#each inlineActions as item (item.id)}
                {@render control(
                    $t(item.title),
                    item.icon,
                    () => void actions.invoke(item.action, item.owner),
                    item.controls,
                    item.pressed?.(),
                    actionDisabled(item.action, item.owner)
                )}
            {/each}
            {#if overflowActions.length}
                <DropdownMenu>
                    <DropdownMenuTrigger>
                        {#snippet child({ props })}
                            <Button
                                {...props}
                                variant="ghost"
                                size="icon-xs"
                                class="size-7"
                                aria-label={$t("workbench.header.moreActions")}
                            >
                                <Ellipsis />
                            </Button>
                        {/snippet}
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" class="max-w-[min(18rem,calc(100vw-1rem))]">
                        {#each overflowActions as item (item.id)}
                            {#if item.pressed}
                                <MenuPrimitive.CheckboxItem
                                    class="menu-row"
                                    checked={item.pressed()}
                                    disabled={actionDisabled(item.action, item.owner)}
                                    onSelect={() => void actions.invoke(item.action, item.owner)}
                                >
                                    <span class="size-toolbar-icon grid place-items-center">
                                        {#if item.pressed()}<Check />{/if}
                                    </span>
                                    {#if item.icon}<item.icon />{/if}
                                    <span class="min-w-0 truncate">{$t(item.title)}</span>
                                </MenuPrimitive.CheckboxItem>
                            {:else}
                                <DropdownMenuItem
                                    disabled={actionDisabled(item.action, item.owner)}
                                    onSelect={() => void actions.invoke(item.action, item.owner)}
                                >
                                    {#if item.icon}<item.icon />{/if}
                                    <span class="min-w-0 truncate">{$t(item.title)}</span>
                                </DropdownMenuItem>
                            {/if}
                        {/each}
                    </DropdownMenuContent>
                </DropdownMenu>
            {/if}

            <DropdownMenu>
                <DropdownMenuTrigger>
                    {#snippet child({ props })}
                        <Button {...props} variant="ghost" size="xs" aria-label={$t("workbench.layout.customize")}>
                            <PanelsTopLeft />
                            <span class="hidden min-[860px]:inline">{$t("workbench.layout.customize")}</span>
                        </Button>
                    {/snippet}
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" class="min-w-[min(17.5rem,calc(100vw-1rem))]">
                    {#each layoutRegions as region (region)}
                        {@render layoutChoice(
                            paneAction(region),
                            $t("workbench." + region),
                            paneIcons[region],
                            isRegionOpen(region)
                        )}
                    {/each}
                    <DropdownMenuSeparator />
                    {@render layoutChoice(actionIDs.focusMode, $t("workbench.layout.focus"), Focus, isFocusMode())}
                    <DropdownMenuItem
                        disabled={actionDisabled({ id: actionIDs.resetLayout })}
                        onSelect={() => void actions.invoke({ id: actionIDs.resetLayout })}
                    >
                        <span class="size-toolbar-icon shrink-0" aria-hidden="true"></span>
                        <RotateCcw />
                        <span class="min-w-0 truncate" title={$t("workbench.layout.reset")}>
                            {$t("workbench.layout.reset")}
                        </span>
                    </DropdownMenuItem>
                </DropdownMenuContent>
            </DropdownMenu>
            {#if customTitlebar}
                {@const maximizeLabel = $t(maximized ? "workbench.window.restore" : "workbench.window.maximize")}
                <div class="ms-1 flex items-center gap-0.5 border-s ps-1">
                    {@render control(
                        $t("workbench.window.minimize"),
                        Minus,
                        () => void Window.Minimise().catch(report)
                    )}
                    {@render control(
                        maximizeLabel,
                        maximized ? Copy : Square,
                        () => void Window.ToggleMaximise().catch(report)
                    )}
                    {@render control(
                        $t("workbench.window.close"),
                        X,
                        () => void Window.Close().catch(report),
                        undefined,
                        undefined,
                        false,
                        true
                    )}
                </div>
            {/if}
        </div>
    </header>
    <Tooltip.Root tether={tooltip}>
        {#snippet children({ payload })}
            <Tooltip.Content side="bottom" sideOffset={4}>{payload}</Tooltip.Content>
        {/snippet}
    </Tooltip.Root>
</Tooltip.Provider>

<style>
    .frameless {
        --wails-draggable: drag;
    }

    :global([data-header-control]) {
        --wails-draggable: no-drag;
    }
</style>
