<script lang="ts">
    import type { Snippet } from 'svelte';
    import * as Dialog from '@milo-platform/ui/dialog';
    let {
        open = $bindable(false),
        title,
        children,
        footer,
        onclose,
        onfocusopen,
        closable = true,
    }: {
        open?: boolean;
        title: string;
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
    <Dialog.Content showCloseButton={closable} onOpenAutoFocus={onfocusopen}>
        <Dialog.Title class="break-words">{title}</Dialog.Title>
        {@render children()}
        {#if footer}<Dialog.Footer>{@render footer()}</Dialog.Footer>{/if}
    </Dialog.Content>
</Dialog.Root>
