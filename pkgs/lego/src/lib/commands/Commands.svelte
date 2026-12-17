<script lang="ts">
    import type { Command } from '../extensions/contributions.svelte';
    import { importFiles } from '../workspace/import-files';
    import QuickAccess from '../monaco/QuickAccess.svelte';
    import QuickOpen from './QuickOpen.svelte';
    import * as Menu from '../components/ui/menubar';
    import PickerDialog from '../components/overlay/PickerDialog.svelte';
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
        service.pick = (folder) => (folder ? folderPicker : picker).click();
        return () => {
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
            service.pick = undefined;
        };
    });
</script>

<input hidden multiple type="file" bind:this={picker} onchange={picked} />
<input
    hidden
    multiple
    type="file"
    bind:this={folderPicker}
    {...{ webkitdirectory: '' }}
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
            <Menu.Item
                disabled={item.disabled}
                onSelect={() => bench.controllers.menuBar.onSelect(item)}
            >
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
{/if}
<PickerDialog
    bind:open={bench.palette}
    bind:query={filter}
    title={t('menu.commandPalette')}
    items={matches}
    select={(item) => bench.controllers.menuBar.onSelect(item)}
    empty="No matching commands"
>
    {#snippet row(item)}{item.title}<kbd>{bench.commands.keybindings.shortcut(item)}</kbd>{/snippet}
</PickerDialog>
<QuickOpen {bench} />

<QuickAccess access={bench.quickAccess} onerror={(message) => bench.notify(message)} />
