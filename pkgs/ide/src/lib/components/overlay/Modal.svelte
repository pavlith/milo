<script lang="ts">
    import type { Snippet } from 'svelte';
    import ModalDialog from '@milo-platform/ui/modal-dialog';
    import * as Dialog from '@milo-platform/ui/dialog';
    let {
        open = $bindable(false),
        title,
        closeLabel,
        children,
        footer,
        onclose,
        onfocusopen,
        closable = true,
    }: {
        open?: boolean;
        title: string;
        closeLabel: string;
        children: Snippet;
        footer?: Snippet;
        onclose?: () => void;
        onfocusopen?: (event: Event) => void;
        closable?: boolean;
    } = $props();
</script>

<Dialog.Root
    {open}
    onOpenChange={(value) => {
        open = value;
        if (!value) onclose?.();
    }}
>
    <ModalDialog {title} {closeLabel} {closable} onOpenAutoFocus={onfocusopen}>
        <div class="min-h-0 overflow-auto p-4">
            {@render children()}
        </div>
        {#if footer}<Dialog.Footer class="border-t border-border p-4">
                {@render footer()}
            </Dialog.Footer>{/if}
    </ModalDialog>
</Dialog.Root>
