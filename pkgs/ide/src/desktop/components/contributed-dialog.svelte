<script lang="ts">
    import { onDestroy } from "svelte";
    import * as AlertDialog from "@milo-platform/ui/alert-dialog";
    import * as Dialog from "@milo-platform/ui/dialog";
    import ModalDialog from "@milo-platform/ui/modal-dialog";
    import { Button } from "@milo-platform/ui/button";
    import { dialogFocus } from "@milo-platform/ui/dialog-focus";
    import type { ContributedDialog } from "../../runtime/shared/contributed-dialog.ts";
    import { useWorkbenchPresentation } from "../../shared/components/context.ts";
    import ContributionContent from "../../shared/components/contribution-content.svelte";

    let { dialog }: { dialog: ContributedDialog } = $props();
    const { translate: t } = useWorkbenchPresentation();
    const confirming = { subscribe: (run: (value: boolean) => void) => dialog.confirming.subscribe(run) };
    const preferredHeight = { subscribe: (run: (value: number | undefined) => void) => dialog.preferredHeight.subscribe(run) };
    const focus = dialogFocus("[data-workbench-focus]");
    const confirmFocus = dialogFocus(() => content?.querySelector("iframe"));
    let content = $state<HTMLElement | null>(null);
    focus.capture();
    onDestroy(() => { if (!dialog.handedOff) focus.restore(); });

    function dismiss(event: Event) {
        event.preventDefault();
        void dialog.requestClose();
    }
</script>

<Dialog.Root open onOpenChange={(open) => { if (!open) void dialog.requestClose(); }}>
    <ModalDialog bind:ref={content} size={dialog.entry.compact ? "sm" : "md"}
        title={$t(dialog.entry.title)} closeLabel={$t("workbench.layout.close", $t(dialog.entry.title))}
        requestClose={() => { void dialog.requestClose(); }}
        aria-describedby={undefined} onCloseAutoFocus={(event) => event.preventDefault()}
        onEscapeKeydown={dismiss} onInteractOutside={(event) => event.preventDefault()}>
        <div class={["flex min-h-0 flex-col overflow-hidden",
            dialog.entry.compact ? "h-[min(9rem,55dvh)]" : "h-[min(36rem,75dvh)]"]}
            style:height={dialog.entry.compact && $preferredHeight ? `min(${$preferredHeight}px, 65dvh)` : undefined}>
            <ContributionContent entry={dialog.entry} props={dialog.props} />
        </div>

        <AlertDialog.Root open={$confirming} onOpenChange={(open) => { if (!open) dialog.decide(false); }}>
            <AlertDialog.Content onOpenAutoFocus={() => confirmFocus.capture()} onCloseAutoFocus={confirmFocus.restore}>
                <AlertDialog.Header>
                    <AlertDialog.Title>{$t("workbench.editor.unsaved")}</AlertDialog.Title>
                    <AlertDialog.Description>{$t("workbench.editor.confirmDiscard", $t(dialog.entry.title))}</AlertDialog.Description>
                </AlertDialog.Header>
                <AlertDialog.Footer>
                    <AlertDialog.Cancel>{$t("workbench.editor.cancel")}</AlertDialog.Cancel>
                    <Button variant="destructive" onclick={() => dialog.decide(true)}>{$t("workbench.editor.discard")}</Button>
                </AlertDialog.Footer>
            </AlertDialog.Content>
        </AlertDialog.Root>
    </ModalDialog>
</Dialog.Root>
