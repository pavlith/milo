<script lang="ts">
    import { untrack } from 'svelte';
    import { provideUIStyleScope } from '@milo-platform/ui/style-scope';
    import { themeColorsStyle } from '@milo-platform/theme/resolver';
    import Modal from '../../src/lib/components/overlay/Modal.svelte';
    import * as Menu from '@milo-platform/ui/context-menu';
    import { Button } from '@milo-platform/ui/button';
    let { name, initial }: { name: string; initial: 'dark' | 'light' } = $props();
    let mode = $state(untrack(() => initial));
    let open = $state(false);
    let density = $state<'compact' | 'comfortable'>('compact');
    const variables = $derived(themeColorsStyle({ mode }));
    provideUIStyleScope({ className: 'ide', style: () => variables, density: () => density });
</script>

<section aria-label={name} class="ide" style={variables} data-density={density}>
    <Button onclick={() => (mode = mode === 'dark' ? 'light' : 'dark')}>Switch {name}</Button>
    <Button onclick={() => (open = true)}>Open {name}</Button>
    <Button onclick={() => (density = density === 'compact' ? 'comfortable' : 'compact')}>
        Density {name}
    </Button>
    <Modal bind:open title={name + ' dialog'} closeLabel="Close">
        <p>Scoped dialog test</p>
        <Button>First action</Button>
        <Button>Last action</Button>
    </Modal>
    <Menu.ContextMenu>
        <Menu.ContextMenuTrigger>Menu {name}</Menu.ContextMenuTrigger>
        <Menu.ContextMenuContent>
            <Menu.ContextMenuItem>First {name}</Menu.ContextMenuItem>
            <Menu.ContextMenuItem disabled>Disabled {name}</Menu.ContextMenuItem>
            <Menu.ContextMenuItem>Last {name}</Menu.ContextMenuItem>
        </Menu.ContextMenuContent>
    </Menu.ContextMenu>
</section>
