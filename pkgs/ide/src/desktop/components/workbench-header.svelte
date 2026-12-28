<script lang="ts" module>
    import { PanelBottom, PanelLeft, PanelRight } from '@lucide/svelte';

    export const paneIcons = { primary: PanelLeft, panel: PanelBottom, secondary: PanelRight };
</script>

<script lang="ts">
    import { Button } from '@milo-platform/ui/button';
    import { Toolbar } from '@milo-platform/ui/toolbar';
    import {
        DropdownMenu,
        DropdownMenuContent,
        DropdownMenuItem,
        DropdownMenuTrigger,
    } from '@milo-platform/ui/dropdown-menu';
    import { DropdownMenu as MenuPrimitive } from 'bits-ui';
    import * as Tooltip from '@milo-platform/ui/tooltip';
    import { useActions } from '@pavlith/ide/runtime/actions/context';
    import { actionIDs, paneAction } from '@pavlith/ide/runtime/actions/ids';
    import { formatShortcut } from '@pavlith/ide/runtime/actions/shortcuts';
    import { useWorkbenchPresentation } from '@pavlith/ide/presentation/context';
    const { translate: t } = useWorkbenchPresentation();
    import type { HeaderAction } from '@pavlith/ide/runtime/contributions';
    import type { ResizableRegion } from '@pavlith/ide/runtime/state';
    import { layoutRegions } from '@pavlith/ide/runtime/actions/layout';
    import { Check, Ellipsis, Search, Terminal } from '@lucide/svelte';
    import type { WindowControls } from '@pavlith/ide/runtime/model/platform';
    import type { Snippet } from 'svelte';

    import { commandCenterWidth, splitHeaderActions } from './header-actions.ts';

    type WindowGlyph = 'minimize' | 'maximize' | 'restore' | 'close';

    interface Props {
        appName: string;
        customTitlebar?: boolean;
        content?: Snippet;
        brand?: Snippet;
        windowControls?: WindowControls;
        applicationMenu?: Snippet;
        items?: readonly HeaderAction[];
        isRegionOpen?: (region: ResizableRegion) => boolean;
    }

    let {
        appName,
        customTitlebar = false,
        windowControls,
        applicationMenu,
        items = [],
        isRegionOpen = () => false,
        content,
        brand,
    }: Props = $props();
    const actions = useActions();
    let searchBinding = $derived($actions.find(({ id }) => id === actionIDs.search)?.binding);
    let searchShortcut = $derived(searchBinding ? formatShortcut(searchBinding) : '');
    let commandBinding = $derived($actions.find(({ id }) => id === actionIDs.commands)?.binding);
    let commandShortcut = $derived(commandBinding ? formatShortcut(commandBinding) : '');
    const shortcutLabel = (label: string, shortcut: string) =>
        shortcut ? label + ' (' + shortcut + ')' : label;
    let header = $state<HTMLElement>();
    let maximized = $state(false);
    let headerWidth = $state(0);
    let leftWidth = $state(0);
    let rightWidth = $state(0);
    let centerWidth = $derived(commandCenterWidth(headerWidth, leftWidth, rightWidth));
    let { inline: inlineActions, overflow: overflowActions } = $derived(
        splitHeaderActions(items, headerWidth)
    );
    const actionDisabled = (id: HeaderAction['action'], owner?: string) => {
        $actions;
        return actions.status(id, owner) !== 'enabled';
    };

    const paneGlyphs: Record<ResizableRegion, { divider: string; fill: string }> = {
        primary: { divider: 'M10.5 3v18', fill: 'M10.5 3H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h5.5Z' },
        panel: { divider: 'M3 15.5h18', fill: 'M3 15.5h18V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z' },
        secondary: { divider: 'M13.5 3v18', fill: 'M13.5 3H19a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-5.5Z' },
    };

    const tooltip = Tooltip.createTether<string>();
    const report = (error: unknown) => console.error('Could not control the window', error);

    $effect(() => {
        const element = header;
        if (!customTitlebar || !element || !windowControls) return;
        const controls = windowControls;
        const off = controls.observeMaximized((value) => (maximized = value));

        const doubleClick = (event: MouseEvent) => {
            if (
                event.button === 0 &&
                event.target instanceof Element &&
                !event.target.closest('[data-header-control]')
            ) {
                void controls.toggleMaximize().catch(report);
            }
        };
        element.addEventListener('dblclick', doubleClick);
        return () => {
            off();
            element.removeEventListener('dblclick', doubleClick);
        };
    });
</script>

{#snippet control(
    label: string,
    Icon: HeaderAction['icon'],
    run: () => void,
    controls?: string,
    pressed?: boolean,
    disabled = false,
    destructive = false,
    accessibleLabel = label,
    glyph?: ResizableRegion | WindowGlyph
)}
    {@const pane = glyph === 'primary' || glyph === 'panel' || glyph === 'secondary' ? glyph : undefined}
    <Tooltip.Trigger tether={tooltip} payload={label}>
        {#snippet child({ props })}
            <Button
                {...props}
                size="icon-xs"
                variant="ghost"
                aria-label={accessibleLabel}
                aria-controls={controls}
                aria-pressed={pressed}
                {disabled}
                class={[
                    pane
                        ? 'text-muted-foreground hover:text-foreground aria-pressed:bg-transparent'
                        : 'aria-pressed:bg-selection aria-pressed:text-selection-foreground',
                    Icon || glyph ? 'size-7' : 'h-7 w-auto px-2',
                    destructive && 'hover:bg-destructive hover:text-destructive-foreground',
                ]}
                onclick={run}
            >
                {#if pane}
                    {@const glyph = paneGlyphs[pane]}
                    <svg
                        class="size-toolbar-icon"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="1.5"
                        aria-hidden="true"
                    >
                        {#if pressed}<path d={glyph.fill} fill="currentColor" stroke="none" />{/if}
                        <rect x="3" y="3" width="18" height="18" rx="2" />
                        <path d={glyph.divider} />
                    </svg>
                {:else if glyph}
                    <svg
                        class="size-toolbar-icon"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="square"
                        aria-hidden="true"
                    >
                        {#if glyph === 'minimize'}
                            <path d="M4 19h16" />
                        {:else if glyph === 'maximize'}
                            <rect x="4" y="4" width="16" height="16" />
                        {:else if glyph === 'restore'}
                            <path d="M4 10v10h10" />
                            <rect x="9" y="4" width="11" height="11" />
                        {:else}
                            <path d="m5 5 14 14m0-14L5 19" />
                        {/if}
                    </svg>
                {:else if Icon}
                    <Icon class="size-toolbar-icon" aria-hidden="true" />
                {:else}
                    <span>{label}</span>
                {/if}
            </Button>
        {/snippet}
    </Tooltip.Trigger>
{/snippet}

{#snippet windowControl(label: string, glyph: WindowGlyph, run: () => Promise<void>)}
    {@render control(
        label,
        undefined,
        () => void run().catch(report),
        undefined,
        undefined,
        false,
        glyph === 'close',
        label,
        glyph
    )}
{/snippet}

<Tooltip.Provider>
    <header
        bind:this={header}
        bind:clientWidth={headerWidth}
        data-region="header"
        class:frameless={customTitlebar}
        class:file-header={!!content}
        class="workbench-header bg-sidebar h-workbench-header grid shrink-0 items-center gap-2 border-b px-2 select-none"
        style:--command-center-width={centerWidth + 'px'}
    >
        {#if content}{@render content()}{:else}
            <div class="flex w-fit max-w-full min-w-0 items-center gap-1.5" bind:clientWidth={leftWidth}>
                {#if brand}{@render brand()}{:else}<span class="truncate text-xs font-semibold">
                        {appName}
                    </span>{/if}
                <div class="min-w-0 scrollbar-none overflow-x-auto" data-header-control>
                    {@render applicationMenu?.()}
                </div>
            </div>
            <div
                class="command-center"
                data-header-control
                role="group"
                aria-label={$t('workbench.header.commandCenter')}
            >
                <Tooltip.Trigger
                    tether={tooltip}
                    payload={shortcutLabel($t('workbench.search.global'), searchShortcut)}
                >
                    {#snippet child({ props })}
                        <Button
                            {...props}
                            variant="ghost"
                            size="xs"
                            class="command-center-search"
                            aria-label={$t('workbench.search.global')}
                            aria-haspopup="dialog"
                            disabled={actionDisabled({ id: actionIDs.search })}
                            data-command-center
                            onclick={() => void actions.invoke({ id: actionIDs.search })}
                        >
                            <Search aria-hidden="true" />
                            <span class="command-center-search-label truncate">
                                {$t('workbench.search')}
                            </span>
                            {#if searchShortcut}<kbd class="command-center-shortcut" aria-hidden="true">
                                    {searchShortcut}
                                </kbd>{/if}
                        </Button>
                    {/snippet}
                </Tooltip.Trigger>
                <Tooltip.Trigger
                    tether={tooltip}
                    payload={shortcutLabel($t('workbench.command'), commandShortcut)}
                >
                    {#snippet child({ props })}
                        <Button
                            {...props}
                            variant="ghost"
                            size="xs"
                            class="command-center-action"
                            aria-label={$t('workbench.command')}
                            aria-haspopup="dialog"
                            disabled={actionDisabled({ id: actionIDs.commands })}
                            onclick={() => void actions.invoke({ id: actionIDs.commands })}
                        >
                            <Terminal aria-hidden="true" />
                            <span class="command-center-action-label">
                                {$t('workbench.header.commands')}
                            </span>
                        </Button>
                    {/snippet}
                </Tooltip.Trigger>
            </div>
            <div class="w-max justify-self-end" bind:clientWidth={rightWidth} data-header-control>
                <Toolbar variant="chrome" style="--milo-toolbar-gap: 2px" data-header-control>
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
                                        aria-label={$t('workbench.header.moreActions')}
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

                    <Toolbar
                        variant="chrome"
                        class={inlineActions.length || overflowActions.length
                            ? 'ms-1 border-s ps-1'
                            : ''}
                        style="--milo-toolbar-gap: 2px"
                        aria-label={$t('workbench.layout.customize')}
                    >
                        {#each layoutRegions as region (region)}
                            {@const id = paneAction(region)}
                            {@const binding = $actions.find((action) => action.id === id)?.binding}
                            {@const label = $t('workbench.' + region)}
                            {@render control(
                                shortcutLabel(
                                    $t(
                                        isRegionOpen(region)
                                            ? 'workbench.command.hide'
                                            : 'workbench.command.show',
                                        label
                                    ),
                                    binding ? formatShortcut(binding) : ''
                                ),
                                paneIcons[region],
                                () => void actions.invoke({ id }),
                                region,
                                isRegionOpen(region),
                                actionDisabled({ id }),
                                false,
                                label,
                                region
                            )}
                        {/each}
                    </Toolbar>
                    {#if customTitlebar && windowControls}
                        {@const maximizeLabel = $t(
                            maximized ? 'workbench.window.restore' : 'workbench.window.maximize'
                        )}
                        <Toolbar variant="chrome" class="ms-2" style="--milo-toolbar-gap: 2px">
                            {@render windowControl(
                                $t('workbench.window.minimize'),
                                'minimize',
                                windowControls.minimize
                            )}
                            {@render windowControl(
                                maximizeLabel,
                                maximized ? 'restore' : 'maximize',
                                windowControls.toggleMaximize
                            )}
                            {@render windowControl(
                                $t('workbench.window.close'),
                                'close',
                                windowControls.close
                            )}
                        </Toolbar>
                    {/if}
                </Toolbar>
            </div>
        {/if}
    </header>
    <Tooltip.Root tether={tooltip}>
        {#snippet children({ payload })}
            <Tooltip.Content side="bottom" sideOffset={4}>{payload}</Tooltip.Content>
        {/snippet}
    </Tooltip.Root>
</Tooltip.Provider>

<style>
    .file-header {
        display: flex;
    }
    .workbench-header {
        grid-template-columns: minmax(0, 1fr) minmax(0, var(--command-center-width)) minmax(
                max-content,
                1fr
            );
    }

    .command-center {
        box-sizing: border-box;
        display: flex;
        align-items: stretch;
        min-inline-size: 0;
        block-size: 28px;
        overflow: hidden;
        border: var(--milo-border-width) solid var(--border);
        border-radius: var(--milo-radius-control);
        background: var(--background);
        container: command-center / inline-size;
    }

    .command-center :global([data-slot='button']) {
        block-size: 100%;
        min-block-size: 0;
        border-radius: 0;
        gap: var(--milo-space-2);
        padding-inline: var(--milo-space-3);
        font-weight: 400;
    }

    .command-center :global(.command-center-search) {
        flex: 1 1 0;
        min-inline-size: 0;
        justify-content: flex-start;
        color: var(--muted-foreground);
    }

    .command-center :global(.command-center-action) {
        flex: none;
        border-inline-start: var(--milo-border-width) solid var(--border);
    }

    .command-center-shortcut {
        margin-inline-start: auto;
        padding: 1px 4px;
        color: var(--muted-foreground);
        border: var(--milo-border-width) solid var(--border);
        border-radius: var(--milo-radius-sm, 3px);
        font-size: 10px;
        line-height: 1.25;
        white-space: nowrap;
    }

    @container command-center (max-width: 20rem) {
        .command-center-shortcut {
            display: none;
        }
    }

    @container command-center (max-width: 12rem) {
        .command-center-action-label {
            display: none;
        }
    }

    @container command-center (max-width: 7rem) {
        .command-center-search-label {
            display: none;
        }
        .command-center :global(.command-center-search) {
            justify-content: center;
        }
    }

    .frameless {
        --wails-draggable: drag;
    }

    :global([data-header-control]) {
        --wails-draggable: no-drag;
    }
</style>
