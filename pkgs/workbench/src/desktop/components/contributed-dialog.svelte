<script lang="ts">
    import { onDestroy } from "svelte";
    import * as AlertDialog from "@milo-platform/ui/alert-dialog";
    import * as Dialog from "@milo-platform/ui/dialog";
    import ModalHeader from "@milo-platform/ui/modal-header";
    import { Button } from "@milo-platform/ui/button";
    import XIcon from "@lucide/svelte/icons/x";
    import { dialogFocus } from "@milo-platform/ui/dialog-focus";
    import type { ContributedDialog } from "../../runtime/shared/contributed-dialog.ts";
    import { useWorkbenchPresentation } from "../../shared/components/context.ts";
    import ContributionContent from "../../shared/components/contribution-content.svelte";

    let { dialog }: { dialog: ContributedDialog } = $props();
    const { translate: t } = useWorkbenchPresentation();
    const confirming = { subscribe: (run: (value: boolean) => void) => dialog.confirming.subscribe(run) };
    const preferredHeight = { subscribe: dialog.preferredHeight.subscribe };
    const focus = dialogFocus("[data-workbench-focus]");
    const confirmFocus = dialogFocus(() => content?.querySelector("iframe"));
    let content = $state<HTMLElement | null>(null);
    focus.capture();
    onDestroy(() => focus.restore());

    function dismiss(event: Event) {
        event.preventDefault();
        void dialog.requestClose();
    }
</script>

<Dialog.Root open onOpenChange={(open) => { if (!open) void dialog.requestClose(); }}>
    <Dialog.Content bind:ref={content} showCloseButton={false} class={["flex flex-col gap-0 overflow-hidden p-0", !dialog.entry.compact && "sm:max-w-2xl"]}
        aria-describedby={undefined} onCloseAutoFocus={(event) => event.preventDefault()}
        onEscapeKeydown={dismiss} onInteractOutside={(event) => event.preventDefault()}>
        <ModalHeader>
            {#snippet title()}<Dialog.Title tabindex={-1} class="text-sm font-semibold">{$t(dialog.entry.title)}</Dialog.Title>{/snippet}
            {#snippet actions()}<Button type="button" variant="ghost" size="icon" aria-label={$t("workbench.layout.close", $t(dialog.entry.title))}
                onclick={() => { void dialog.requestClose(); }}><XIcon aria-hidden="true" /></Button>{/snippet}
        </ModalHeader>
        <div class={["flex min-h-0 flex-col", !$preferredHeight && (dialog.entry.compact ? "h-[min(9rem,55dvh)]" : "h-[min(32rem,75dvh)]")]}
            style:height={$preferredHeight ? `min(${$preferredHeight}px, ${dialog.entry.compact ? "65dvh" : "75dvh"})` : undefined}>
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
    </Dialog.Content>
</Dialog.Root>
