<script lang="ts">
    import type { Snippet } from "svelte";
    import ModalFooter from "../modal-footer.svelte";
    import ModalBody from "../modal-body.svelte";
    import { Button } from "../../components/button/index.ts";

    let { children, feedback, submit, cancel, saveLabel, cancelLabel, disabled, busy }: {
        children: Snippet;
        feedback?: Snippet;
        submit: (event: SubmitEvent) => void;
        cancel: () => void;
        saveLabel: string;
        cancelLabel: string;
        disabled: boolean;
        busy: boolean;
    } = $props();
</script>

<form data-slot="modal-form" class="flex h-full min-h-0 min-w-0 flex-1 flex-col overflow-hidden" onsubmit={submit} aria-busy={busy || undefined}>
    <ModalBody>
        {@render children()}
    </ModalBody>
    <ModalFooter>
        {#if feedback}<div class="min-w-0 basis-full">{@render feedback()}</div>{/if}
        <Button type="button" variant="outline" disabled={busy} onclick={cancel}>{cancelLabel}</Button>
        <Button type="submit" variant="primary" loading={busy} {disabled}>{saveLabel}</Button>
    </ModalFooter>
</form>
