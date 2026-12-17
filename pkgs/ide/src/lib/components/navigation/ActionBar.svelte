<script lang="ts">
    import Toolbar from '../layout/Toolbar.svelte';
    import { Button } from '@milo-platform/ui/button';
    import type { Command } from '../../extensions/contributions.svelte';
    import type { WorkbenchState } from '../../workbench/state.svelte';
    let {
        bench,
        items,
        label,
        onaction,
    }: {
        onaction?: (command: Command) => void;
        bench: WorkbenchState;
        items: Command[];
        label: string;
    } = $props();
</script>

<Toolbar {label}>
    {#each items as item (item.id)}
        <Button
            size="sm"
            variant="ghost"
            disabled={item.disabled}
            title={bench.commands.keybindings.shortcut(item)}
            onclick={() => {
                onaction?.(item);
                void bench.commands.run(item);
            }}
        >
            {item.title}
        </Button>
    {/each}
</Toolbar>
