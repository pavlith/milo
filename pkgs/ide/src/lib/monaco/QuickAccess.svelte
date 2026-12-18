<script lang="ts">
    import { CommandPicker } from '@milo-platform/ui/command';
    import type { QuickAccess, QuickAccessItem } from './quick-access.svelte';

    let {
        access,
        onerror,
        closeLabel,
    }: { closeLabel: string; access: QuickAccess; onerror: (message: string) => void } = $props();
    async function select(item: QuickAccessItem) {
        access.close();
        try {
            await item.select();
        } catch (error) {
            onerror(String(error));
        }
    }
</script>

{#if access.active}
    {#key access.active}
        <CommandPicker
            {closeLabel}
            open
            bind:query={access.query}
            title={access.active.label}
            items={access.items}
            keyOf={(item) => item.id}
            {select}
            resetOnOpen={false}
            onclose={() => access.close()}
        >
            {#snippet row(item)}{item.label}{/snippet}
        </CommandPicker>
    {/key}
{/if}
