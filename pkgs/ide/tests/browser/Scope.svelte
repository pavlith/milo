<script lang="ts">
    import { provideUIStyleScope } from '@milo-platform/ui/style-scope';
    import { themeColorsStyle } from '@milo-platform/theme/resolver';
    import * as Dialog from '@milo-platform/ui/dialog';
    import * as Menu from '@milo-platform/ui/context-menu';
    import { Button } from '@milo-platform/ui/button';
    let { name, initial }: { name: string; initial: 'dark' | 'light' } = $props();
    let mode = $state(initial);
    let open = $state(false);
    const variables = $derived(themeColorsStyle({ mode }));
    provideUIStyleScope({ className: 'ide', style: () => variables });
</script>
<section aria-label={name} class="ide" style={variables}>
    <Button onclick={() => mode = mode === 'dark' ? 'light' : 'dark'}>Switch {name}</Button>
    <Dialog.Root bind:open>
        <Button onclick={() => open = true}>Open {name}</Button>
        <Dialog.Content>
            <Dialog.Title>{name} dialog</Dialog.Title>
            <Dialog.Description>Scoped dialog test</Dialog.Description>
            <Button>First action</Button>
            <Button>Last action</Button>
        </Dialog.Content>
    </Dialog.Root>
    <Menu.ContextMenu>
        <Menu.ContextMenuTrigger>Menu {name}</Menu.ContextMenuTrigger>
        <Menu.ContextMenuContent>
            <Menu.ContextMenuItem>First {name}</Menu.ContextMenuItem>
            <Menu.ContextMenuItem disabled>Disabled {name}</Menu.ContextMenuItem>
            <Menu.ContextMenuItem>Last {name}</Menu.ContextMenuItem>
        </Menu.ContextMenuContent>
    </Menu.ContextMenu>
</section>
