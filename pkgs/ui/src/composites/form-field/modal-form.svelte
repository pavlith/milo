<script lang="ts">
    import type { Snippet } from "svelte";
    import ModalFooter from "../modal-footer.svelte";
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
    <ModalFooter>
        <Button type="button" variant="outline" disabled={busy} onclick={cancel}>{cancelLabel}</Button>
        <Button type="submit" variant="primary" loading={busy} {disabled}>{saveLabel}</Button>
    </ModalFooter>
</form>
