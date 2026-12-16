<script lang="ts">
    import type { Snippet } from "svelte";
    import { DialogFooter } from "../../components/dialog/index.ts";
    import ModalBody from "../modal-body.svelte";
    import { Button } from "../../components/button/index.ts";

    let { children, submit, cancel, saveLabel, cancelLabel, disabled, busy }: {
        children: Snippet;
        submit: (event: SubmitEvent) => void;
        cancel: () => void;
        saveLabel: string;
        cancelLabel: string;
        disabled: boolean;
        busy: boolean;
    } = $props();
</script>

<form class="flex h-full min-h-0 flex-col" onsubmit={submit} aria-busy={busy || undefined}>
    <ModalBody>
        {@render children()}
    </ModalBody>
    <DialogFooter class="min-h-14 shrink-0 items-center border-t border-border/60 px-4 py-2.5">
        <Button type="button" variant="outline" disabled={busy} onclick={cancel}>{cancelLabel}</Button>
        <Button type="submit" variant="primary" loading={busy} {disabled}>{saveLabel}</Button>
    </DialogFooter>
</form>
