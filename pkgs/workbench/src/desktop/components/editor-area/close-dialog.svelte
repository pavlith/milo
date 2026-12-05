<script lang="ts" module>
    import type { CloseDecision, ClosePrompt, EditorFeedback, EditorOperation } from "@milo-platform/workbench/editors/lifecycle";
    import type { EditorTab } from "@milo-platform/workbench/editors/model";
    import { tick } from "svelte";

    export class EditorCloseDialog implements EditorFeedback {
        prompt = $state.raw<ClosePrompt & { resolve: (decision: CloseDecision) => void }>();
        failure = $state.raw<{ tab: EditorTab; operation: EditorOperation }>();

        confirm(prompt: ClosePrompt): Promise<CloseDecision> {
            return new Promise((resolve) => (this.prompt = { ...prompt, resolve }));
        }

        failed(tab: EditorTab, operation: EditorOperation): void {
            this.failure = { tab, operation };
        }

        respond(decision: CloseDecision): void {
            const prompt = this.prompt;
            this.prompt = undefined;
            void tick().then(() => prompt?.resolve(decision));
        }

        dismiss(): void {
            if (this.prompt) this.respond("cancel");
            else this.failure = undefined;
        }
    }
</script>

<script lang="ts">
    import * as AlertDialog from "@milo-platform/ui/alert-dialog";
    import { Button } from "@milo-platform/ui/button";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();

    let { dialog, portal }: { dialog: EditorCloseDialog; portal?: HTMLElement } = $props();
</script>

<AlertDialog.Root open={!!(dialog.prompt || dialog.failure)} onOpenChange={(open) => !open && dialog.dismiss()}>
    <AlertDialog.Content portalProps={portal ? { to: portal } : undefined}>
        {#if dialog.prompt}
            {@const { tab, canSave } = dialog.prompt}
            <AlertDialog.Header>
                <AlertDialog.Title>{$t("workbench.editor.unsaved")}</AlertDialog.Title>
                <AlertDialog.Description>
                    {$t(canSave ? "workbench.editor.confirmSave" : "workbench.editor.confirmDiscard", $t(tab.title))}
                </AlertDialog.Description>
            </AlertDialog.Header>
            <AlertDialog.Footer>
                <AlertDialog.Cancel>{$t("workbench.editor.cancel")}</AlertDialog.Cancel>
                <Button variant="destructive" onclick={() => dialog.respond("discard")}>
                    {$t("workbench.editor.discard")}
                </Button>
                {#if canSave}
                    <Button onclick={() => dialog.respond("save")}>{$t("workbench.editor.save")}</Button>
                {/if}
            </AlertDialog.Footer>
        {:else if dialog.failure}
            {@const { tab, operation } = dialog.failure}
            <AlertDialog.Header>
                <AlertDialog.Title>{$t("workbench.editor.operationFailed")}</AlertDialog.Title>
                <AlertDialog.Description>
                    {$t("workbench.editor.failed." + operation, $t(tab.title))}
                </AlertDialog.Description>
            </AlertDialog.Header>
            <AlertDialog.Footer>
                <AlertDialog.Cancel>{$t("workbench.editor.ok")}</AlertDialog.Cancel>
            </AlertDialog.Footer>
        {/if}
    </AlertDialog.Content>
</AlertDialog.Root>
