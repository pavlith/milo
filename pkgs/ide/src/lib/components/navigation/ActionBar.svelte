<script lang="ts">
    import { ActionBar } from '@milo-platform/ui/toolbar';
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

<ActionBar
    {items}
    {label}
    shortcut={(item) => bench.commands.keybindings.shortcut(item)}
    execute={(item) => {
        onaction?.(item);
        return bench.commands.run(item);
    }}
/>
