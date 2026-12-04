<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import * as Dialog from "@milo-platform/ui/dialog";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();
    import type { Snippet } from "svelte";

    let {
        open,
        onOpenChange,
        portal,
        restoreFocus,
        children,
    }: {
        open: boolean;
        onOpenChange: (open: boolean) => void;
        portal: HTMLElement;
        restoreFocus: () => void;
        children: Snippet;
    } = $props();
</script>

<Dialog.Root {open} {onOpenChange}>
    <Dialog.Content
        class="mobile-action-sheet"
        showCloseButton={false}
        portalProps={{ to: portal }}
        aria-describedby={undefined}
        onCloseAutoFocus={(event) => {
            event.preventDefault();
            restoreFocus();
        }}
    >
        <Dialog.Title>{$t("mobile.actions")}</Dialog.Title>
        {@render children()}
        <Button variant="outline" onclick={() => onOpenChange(false)}>{$t("workbench.editor.cancel")}</Button>
    </Dialog.Content>
</Dialog.Root>
