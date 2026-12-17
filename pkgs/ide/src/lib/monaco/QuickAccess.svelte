<script lang="ts">
    import PickerDialog from '../components/overlay/PickerDialog.svelte';
    import type { QuickAccess, QuickAccessItem } from './quick-access.svelte';

    let { access, onerror }: { access: QuickAccess; onerror: (message: string) => void } = $props();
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
        <PickerDialog
            open
            bind:query={access.query}
            title={access.active.label}
            items={access.items}
            {select}
            resetOnOpen={false}
            onclose={() => access.close()}
        >
            {#snippet row(item)}{item.label}{/snippet}
        </PickerDialog>
    {/key}
{/if}
