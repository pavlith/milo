<script lang="ts">
    import {
        CommandPicker,
        CommandGroup,
        CommandItem,
        CommandList,
        CommandShortcut,
    } from '@milo-platform/ui/command';
    import { Button } from '@milo-platform/ui/button';
    import { Select } from '@milo-platform/ui/select';
    import { LoadingState } from '@milo-platform/ui/loading-state';
    import { EmptyState } from '@milo-platform/ui/empty-state';
    import { ErrorState } from '@milo-platform/ui/error-state';
    import { useWorkbenchPresentation } from '@pavlith/ide/presentation/context';
    const { translate: t } = useWorkbenchPresentation();
    import { useActions } from '@pavlith/ide/runtime/actions/context';
    import {
        titleOf,
        type ActionIcon,
        type Binding,
        type Reference,
    } from '@pavlith/ide/runtime/actions/registry';
    import { formatShortcut } from '@pavlith/ide/runtime/actions/shortcuts';
    import {
        commandKey,
        loadCommandHistory,
        rememberCommand,
    } from '@pavlith/ide/runtime/actions/history';
    import { highlightMatch, rankMatches, searchTerms } from '@pavlith/ide/runtime/search/fuzzy';
    import type { SearchGroup } from '@pavlith/ide/runtime/search/registry';
    import type { WorkbenchRuntime } from '@pavlith/ide/runtime/shared/runtime';
    import { onDestroy, tick, untrack } from 'svelte';
    import { rankWorkbenchActions } from '@pavlith/ide/runtime/shared/search';

    let {
        open = $bindable(false),
        query = $bindable(''),
        runtime,
        origin,
        providerScope,
    }: {
        open: boolean;
        query: string;
        runtime: WorkbenchRuntime;
        origin?: HTMLElement;
        providerScope?: string;
    } = $props();

    const actions = useActions();
    const { preferences, root } = useWorkbenchPresentation();
    let groups = $state.raw<readonly SearchGroup[]>([]);
    let selected = $state('');
    let input = $state<HTMLInputElement | null>(null);
    let shortcutList = $state<HTMLDivElement>();
    let finishSelection: (() => void) | undefined;
    const { searches, createSearchSession, lifetime } = untrack(() => runtime);
    let scope = $state('');
    const scopes = $derived([
        ...new Map(
            $searches.flatMap((provider) =>
                provider.scope ? [[provider.scope, provider.label] as const] : []
            )
        ),
    ]);
    const searchScope = $derived(scopes.some(([id]) => id === scope) ? scope : undefined);
    const session = createSearchSession((update) => (groups = update));
    onDestroy(() => {
        session.cancel();
        finishSelection?.();
        finishSelection = undefined;
    });
    let history = $state.raw(loadCommandHistory(preferences));
    let commandMode = $derived(query.startsWith('>'));
    let shortcutMode = $derived(query.startsWith('?'));
    let terms = $derived(searchTerms(commandMode || shortcutMode ? query.slice(1) : query));
    let recentOrder = $derived(new Map(history.map((entry, index) => [commandKey(entry), index])));
    let commands = $derived.by(() => {
        if (!open || !commandMode) return [];
        return rankWorkbenchActions(actions, $actions, $t, terms, '', (item) => {
            const index = recentOrder.get(commandKey(item));
            return index === undefined ? 0 : 30 - index;
        });
    });
    let commandGroups = $derived.by(() => {
        const grouped = new Map<string, typeof commands>();
        for (const command of commands) {
            const label =
                !terms.length && recentOrder.has(commandKey(command))
                    ? $t('workbench.command.recent')
                    : command.category || $t('workbench.command.other');
            const group = grouped.get(label);
            if (group) group.push(command);
            else grouped.set(label, [command]);
        }
        return [...grouped].map(([label, items]) => ({ label, items }));
    });
    let shortcuts = $derived.by(() => {
        if (!open || !shortcutMode) return [];
        return rankMatches(
            $actions
                .filter((action) => action.binding)
                .map((action) => ({
                    id: action.id,
                    title: titleOf(action.title, $t),
                    category: action.category && $t(action.category),
                    binding: actions.shortcuts.get(action.id, formatShortcut(action.binding!)),
                })),
            terms,
            (item) => [item.title, item.binding, item.category, item.id]
        );
    });
    let loading = $derived(!commandMode && !shortcutMode && groups.some(({ pending }) => pending));
    let hasResults = $derived(
        shortcutMode
            ? shortcuts.length > 0
            : commandMode
              ? commands.length > 0
              : groups.some(({ results }) => results.length)
    );

    $effect(() => {
        const input = query;
        if (!open || input.startsWith('>') || input.startsWith('?')) return;
        $t;
        session.query(input, $searches, providerScope ?? searchScope);
        return session.cancel;
    });

    $effect(() => {
        // Keep the user's selection during progressive delivery if it still exists.
        $actions;
        const ids = shortcutMode
            ? []
            : commandMode
              ? commandGroups.flatMap(({ items }) => items.map(({ id }) => id))
              : groups.flatMap(({ results }) =>
                    results
                        .filter(
                            (result) =>
                                result.action &&
                                actions.status(result.action, result.owner) === 'enabled'
                        )
                        .map(resultKey)
                );
        if (!ids.includes(untrack(() => selected))) selected = ids[0] ?? '';
    });

    const selectedResult = $derived(
        !commandMode && !shortcutMode
            ? groups.flatMap((group) => group.results).find((result) => resultKey(result) === selected)
            : undefined
    );
    const selectedDetail = $derived.by(() => {
        $actions;
        const result = selectedResult;
        if (!result?.detailAction || actions.status(result.detailAction, result.owner) !== 'enabled')
            return undefined;
        const action = actions.lookup(result.detailAction.id);
        return action
            ? { ref: result.detailAction, owner: result.owner, title: titleOf(action.title, $t) }
            : undefined;
    });

    function resultKey(result: { id: string; provider: string }) {
        return result.provider + ':' + result.id;
    }

    function select(ref: Reference, owner = '') {
        if (!open || finishSelection) return;
        const action = actions.lookup(ref.id);
        void actions
            .invoke(ref, owner, {
                signal: lifetime.signal,
                beforeRun: () =>
                    new Promise<void>((resolve) => {
                        finishSelection = resolve;
                        session.cancel();
                        open = false;
                    }),
            })
            .then((success) => {
                if (
                    success &&
                    !lifetime.signal.aborted &&
                    action &&
                    action.listed !== false &&
                    !Object.keys(ref.args ?? {}).length
                ) {
                    history = rememberCommand(history, action, preferences);
                }
            });
    }

    function scrollShortcuts(event: KeyboardEvent) {
        if (
            !shortcutMode ||
            !shortcutList ||
            event.isComposing ||
            event.ctrlKey ||
            event.metaKey ||
            event.altKey ||
            event.shiftKey
        )
            return;
        const distance =
            event.key === 'ArrowDown'
                ? 36
                : event.key === 'ArrowUp'
                  ? -36
                  : event.key === 'PageDown'
                    ? shortcutList.clientHeight
                    : event.key === 'PageUp'
                      ? -shortcutList.clientHeight
                      : 0;
        if (!distance) return;
        event.preventDefault();
        event.stopPropagation();
        shortcutList.scrollTop += distance;
    }

    function focusInput(event: Event) {
        event.preventDefault();
        void tick().then(() => {
            if (lifetime.signal.aborted || !open || !input?.isConnected) return;
            input.focus({ preventScroll: true });
            input.setSelectionRange(input.value.length, input.value.length);
        });
    }

    let openedOrigin: HTMLElement | undefined;
    let wasOpen = false;
    $effect.pre(() => {
        if (open && !wasOpen) {
            const active = document.activeElement;
            openedOrigin = origin ?? (active instanceof HTMLElement ? active : undefined);
        }
        wasOpen = open;
    });

    function restoreFocus(event: Event) {
        event.preventDefault();
        const finish = finishSelection;
        scope = '';
        const trigger = origin ?? openedOrigin;
        finishSelection = undefined;
        queueMicrotask(() => {
            if (!lifetime.signal.aborted && !open) {
                const shell = root?.();
                const target = trigger?.isConnected && trigger !== document.body && trigger.getClientRects().length
                    ? trigger : shell?.querySelector<HTMLElement>('[data-command-center]') ?? shell;
                target?.focus({ preventScroll: true });
            }
            finish?.();
        });
    }
</script>

{#snippet highlighted(value: string)}
    {#each highlightMatch(value, terms) as part}
        {#if part.match}<mark class="bg-transparent font-semibold text-current underline">
                {part.text}
            </mark>{:else}{part.text}{/if}
    {/each}
{/snippet}

{#snippet item(
    key: string,
    title: string,
    icon: ActionIcon | undefined,
    description: string | undefined,
    binding: Binding | undefined,
    ref: Reference | undefined,
    owner = ''
)}
    <CommandItem
        class="min-h-9 gap-3 px-3 py-1.5 [&>svg:last-child]:hidden"
        value={key}
        disabled={!ref || actions.status(ref, owner) !== 'enabled'}
        onSelect={() => {
            if (ref) select(ref, owner);
        }}
    >
        <span class="flex size-4 shrink-0 items-center justify-center" aria-hidden="true">
            {#if icon}{@const Icon = icon}<Icon />{/if}
        </span>
        <span class="min-w-0 flex-1 truncate">
            {@render highlighted(title)}
            {#if description}<span class="text-muted-foreground ms-2 text-xs">
                    {@render highlighted(description)}
                </span>{/if}
        </span>
        {#if binding}
            <CommandShortcut
                class="border-border shrink-0 rounded border px-1.5 py-0.5 font-mono text-[11px] leading-none tracking-normal whitespace-nowrap"
            >
                {ref ? actions.shortcuts.get(ref.id, formatShortcut(binding)) : formatShortcut(binding)}
            </CommandShortcut>
        {/if}
    </CommandItem>
{/snippet}

<CommandPicker
    bind:open
    bind:query
    bind:selected
    bind:input
    title={$t(
        shortcutMode ? 'workbench.shortcuts' : commandMode ? 'workbench.command' : 'workbench.search'
    )}
    closeLabel={$t('pane.header.menu.close.self')}
    inputLabel={$t(
        shortcutMode
            ? 'workbench.shortcuts.placeholder'
            : commandMode
              ? 'workbench.command.placeholder'
              : 'workbench.search.placeholder'
    )}
    placeholder={$t(
        shortcutMode
            ? 'workbench.shortcuts.placeholder'
            : commandMode
              ? 'workbench.command.placeholder'
              : 'workbench.search.placeholder'
    )}
    maxlength={256}
    resetOnOpen={false}
    onOpenAutoFocus={focusInput}
    onCloseAutoFocus={restoreFocus}
    onInputKeydown={scrollShortcuts}
    items={[] as string[]}
    keyOf={(item) => item}
    select={() => {}}
    class="top-[calc(var(--milo-workbench-header)+0.5rem)]! translate-y-0! sm:max-w-[32rem]"
>
    {#snippet row(item)}{item}{/snippet}
    {#snippet results()}
        {#if !commandMode && !shortcutMode && scopes.length && !providerScope}
            <div class="border-b px-3 py-1.5">
                <Select class="max-w-full" bind:value={scope} aria-label={$t('workbench.search.scope')}>
                    <option value="">{$t('workbench.search.allSources')}</option>
                    {#each scopes as [id, label] (id)}<option value={id}>{$t(label)}</option>{/each}
                </Select>
            </div>
        {/if}
        {#if shortcutMode}
            <div
                bind:this={shortcutList}
                class="max-h-[min(22rem,calc(88dvh_-_5rem))] min-h-0 overflow-y-auto scrollbar-thin p-2"
            >
                <ul aria-label={$t('workbench.shortcuts')} class="divide-y">
                    {#each shortcuts as shortcut (shortcut.id)}
                        <li class="flex min-h-9 items-center gap-3 px-3 py-1.5">
                            <span class="min-w-0 flex-1 wrap-anywhere">
                                {@render highlighted(shortcut.title)}
                            </span>
                            <kbd
                                class="border-border shrink-0 rounded border px-1.5 py-0.5 font-mono text-xs whitespace-nowrap"
                            >
                                {@render highlighted(shortcut.binding)}
                            </kbd>
                        </li>
                    {/each}
                </ul>
                {#if !hasResults}
                    <EmptyState
                        role="status"
                        class="text-muted-foreground px-3 py-8"
                        message={$t('workbench.shortcuts.empty')}
                    />
                {/if}
            </div>
        {:else}
            <CommandList
                class="max-h-[min(22rem,calc(88dvh_-_5rem))] min-h-0 scroll-py-2 scrollbar-thin p-2"
            >
                {#if commandMode}
                    {#each commandGroups as group (group.label)}
                        <CommandGroup forceMount heading={group.label}>
                            {#each group.items as command (command.id)}
                                {@render item(
                                    command.id,
                                    command.title,
                                    command.icon,
                                    command.description,
                                    command.binding,
                                    {
                                        id: command.id,
                                    }
                                )}
                            {/each}
                        </CommandGroup>
                    {/each}
                {:else}
                    {#each groups as group (group.provider.id)}
                        {#if group.results.length}
                            <CommandGroup forceMount heading={$t(group.provider.label)}>
                                {#each group.results as result (result.id)}
                                    {@const binding =
                                        result.action && actions.lookup(result.action.id)?.binding}
                                    {@render item(
                                        resultKey(result),
                                        $t({ en: result.title, ru: result.titleRU }),
                                        result.icon,
                                        result.description &&
                                            $t({ en: result.description, ru: result.descriptionRU }),
                                        binding,
                                        result.action,
                                        result.owner
                                    )}
                                {/each}
                            </CommandGroup>
                        {/if}
                        {#if group.partial}<p
                                role="status"
                                class="text-muted-foreground px-3 py-1.5 text-xs"
                            >
                                {$t('workbench.search.partial', $t(group.provider.label))}
                            </p>{/if}
                        {#if group.error}
                            <ErrorState
                                role="status"
                                class="px-3 py-1.5 text-xs"
                                message={$t('workbench.search.' + group.error, $t(group.provider.label))}
                            />
                        {/if}
                    {/each}
                {/if}
                {#if loading}
                    <LoadingState class="px-3 py-2 text-xs" message={$t('system.loading')} />
                {:else if !hasResults}
                    <EmptyState
                        role="status"
                        class="text-muted-foreground px-3 py-8"
                        message={$t(commandMode ? 'workbench.command.empty' : 'workbench.search.empty')}
                    />
                {/if}
            </CommandList>
            {#if selectedDetail}
                <div class="border-t flex items-center justify-between gap-2 px-3 py-2">
                    <span class="text-muted-foreground text-xs min-w-0 truncate">
                        {selectedResult?.title}
                    </span>
                    <Button
                        size="sm"
                        variant="outline"
                        onclick={() => {
                            if (selectedDetail) select(selectedDetail.ref, selectedDetail.owner);
                        }}
                    >
                        {selectedDetail.title}
                    </Button>
                </div>
            {/if}
        {/if}
    {/snippet}
</CommandPicker>
