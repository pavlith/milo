<script lang="ts">
    import type { Snippet } from "svelte";
    import { DialogFooter } from "../../components/dialog/index.ts";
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
    <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain px-5 py-4">
        {@render children()}
    </div>
    <DialogFooter class="shrink-0 border-t px-5 py-3">
        <Button type="button" variant="outline" disabled={busy} onclick={cancel}>{cancelLabel}</Button>
        <Button type="submit" variant="primary" loading={busy} {disabled}>{saveLabel}</Button>
    </DialogFooter>
</form>
