<script lang="ts">
    import { Atom } from '@lucide/svelte';
    import { constants as ids } from '../commands/constants';
    import type { WorkbenchState } from '../workbench/state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    const keys = $derived(bench.commands.keybindings);
    const t = (key: string) => bench.prefs.t(key);
</script>

<div class="m-auto space-y-3 p-4">
    <Atom size={60} class="mx-auto text-[color:var(--muted-foreground)]" />
    <h2 class="text-lg font-semibold">{t('molecule.welcome')}</h2>
    {#each [ids.MENU_FILE_OPEN, ids.NEW_FILE_COMMAND_ID, 'QuickOpenFile', ids.MENU_QUICK_COMMAND, ids.ACTION_QUICK_ACCESS_SETTINGS, ids.ACTION_SELECT_THEME] as id}
        {@const command = bench.commands.get(id)}
        {#if command}
            <button
                class="flex w-full items-center justify-between gap-6 text-[color:var(--primary)] hover:underline"
                disabled={command.disabled}
                onclick={() => bench.commands.run(command)}
            >
                {command.title}<kbd class="text-xs text-[color:var(--muted-foreground)]">
                    {keys.convertSimpleKeybindingToString(keys.queryGlobalKeybinding(id))}
                </kbd>
            </button>
        {/if}
    {/each}
</div>
