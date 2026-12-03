<script lang="ts">
    import { Button } from "$lib/components/ui/button";
    import * as Dialog from "$lib/components/ui/dialog";
    import { t } from "$lib/i18n";
    import type { Snippet } from "svelte";

    let {
        open,
        onOpenChange,
        portal,
        children,
    }: {
        open: boolean;
        onOpenChange: (open: boolean) => void;
        portal: HTMLElement;
        children: Snippet;
    } = $props();
</script>

<Dialog.Root {open} {onOpenChange}>
    <Dialog.Content
        class="mobile-action-sheet"
        showCloseButton={false}
        portalProps={{ to: portal }}
        aria-describedby={undefined}
    >
        <Dialog.Title>{$t("mobile.actions")}</Dialog.Title>
        {@render children()}
        <Button variant="outline" onclick={() => onOpenChange(false)}>{$t("workbench.editor.cancel")}</Button>
    </Dialog.Content>
</Dialog.Root>
