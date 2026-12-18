<script lang="ts">
    import { untrack } from 'svelte';
    import AppMenu from '../../desktop/components/app-menu.svelte';
    import type { Command } from '../extensions/contributions.svelte';
    import { importFiles } from '../workspace/import-files';
    import QuickAccess from '../monaco/QuickAccess.svelte';
    import QuickOpen from './QuickOpen.svelte';
    import * as Menu from '@milo-platform/ui/menubar';
    import { CommandPicker } from '@milo-platform/ui/command';
    import type { WorkbenchState } from '../workbench/state.svelte';

    let picker: HTMLInputElement;
    let folderPicker: HTMLInputElement;
    function picked(event: Event) {
        const input = event.currentTarget as HTMLInputElement;
        const files = Array.from(input.files ?? []);
        input.value = '';
        void importFiles(bench, files);
    }
    let { bench }: { bench: WorkbenchState } = $props();
    const registry = untrack(() => bench.runtime.contributions.menus);
    const t = (key: string) => bench.prefs.t(key);
    let filter = $state('');
    let menus = $derived(bench.commands.menus);
    let commands = $derived(bench.commands.items);
    let matches = $derived(
        commands.filter(
            (item) => !item.disabled && item.title.toLowerCase().includes(filter.toLowerCase())
        )
    );
    $effect(() => {
        const service = bench.commands;
        const commandPicker = bench.quickAccess.register({
            prefix: '>',
            label: t('menu.commandPalette'),
            items: (query) =>
                service.items
                    .filter(
                        (command) =>
                            !command.disabled &&
                            command.title.toLowerCase().includes(query.toLowerCase())
                    )
                    .map((command) => ({
                        id: command.id,
                        label: command.title,
                        select: () => service.run(command),
                    })),
        });
        const pick = (folder: boolean) => (folder ? folderPicker : picker).click();
        service.pick = pick;
        return () => {
            commandPicker.dispose();
            if (service.pick === pick) service.pick = undefined;
        };
    });
</script>

<input hidden multiple type="file" bind:this={picker} onchange={picked} />
<input
    hidden
    multiple
    type="file"
    bind:this={folderPicker}
    {...{ webkitdirectory: true }}
    onchange={picked}
/>
{#snippet entries(items: Command[])}
    {#each items as item}
        {#if item.children}
            <Menu.Sub>
                <Menu.SubTrigger disabled={item.disabled}>{item.title}</Menu.SubTrigger>
                <Menu.SubContent>{@render entries(item.children)}</Menu.SubContent>
            </Menu.Sub>
        {:else}
            <Menu.Item disabled={item.disabled} onSelect={() => bench.commands.run(item)}>
                {item.title}<Menu.Shortcut>{bench.commands.keybindings.shortcut(item)}</Menu.Shortcut>
            </Menu.Item>
        {/if}
    {/each}
{/snippet}
{#if bench.prefs.menu && bench.builtin.enabled('builtInMenuBarData')}
    <Menu.Root class="h-auto border-0 bg-transparent p-0">
        {#each bench.prefs.verticalMenu ? [{ title: '☰', items: menus.flatMap((menu) => menu.items) }] : menus as menu}
            <Menu.Menu>
                <Menu.Trigger>{menu.title}</Menu.Trigger>
                <Menu.Content class="max-h-[80vh] overflow-auto">
                    {@render entries(menu.items)}
                </Menu.Content>
            </Menu.Menu>
        {/each}
    </Menu.Root>
    {#if $registry.get(undefined)?.length}<AppMenu menu={registry} />{/if}
{/if}
<CommandPicker
    closeLabel={t('editor.close')}
    bind:open={bench.palette}
    bind:query={filter}
    title={t('menu.commandPalette')}
    items={matches}
    keyOf={(item) => item.id}
    select={(item) => bench.commands.run(item)}
    empty={t('picker.commands.empty')}
>
    {#snippet row(item)}{item.title}<kbd>{bench.commands.keybindings.shortcut(item)}</kbd>{/snippet}
</CommandPicker>
<QuickOpen {bench} />

<QuickAccess
    closeLabel={t('editor.close')}
    access={bench.quickAccess}
    onerror={(message) => bench.notify(message)}
/>
