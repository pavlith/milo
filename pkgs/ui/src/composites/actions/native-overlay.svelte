<script lang="ts">
    import { onDestroy, type Snippet } from "svelte";
    import { dialogFocus } from "../../components/dialog/dialog-focus";

    let { title, titleId, descriptionId, sheet, alert, busy, onDismiss, onOpenChange, fallback, children }: {
        title: string;
        titleId?: string;
        descriptionId?: string;
        sheet?: boolean;
        alert?: boolean;
        busy?: boolean;
        onDismiss?: () => void;
        onOpenChange?: (open: boolean) => void;
        fallback?: () => HTMLElement | undefined;
        children: Snippet;
    } = $props();

    let dialog: HTMLDialogElement;
    let origin: HTMLElement | undefined;
    let outside = false;
    let opened = false;
    onDestroy(() => { if (opened) { opened = false; onOpenChange?.(false); } });
    const focus = dialogFocus(() => fallback?.());

    export function show(from?: HTMLElement) {
        if (!dialog?.isConnected || dialog.open) return;
        origin = from ?? (document.activeElement instanceof HTMLElement ? document.activeElement : undefined);
        focus.capture(origin);
        dialog.showModal();
        opened = true;
        onOpenChange?.(true);
    }

    export function dismiss() {
        const from = origin;
        if (dialog.open) {
            dialog.close();
            close();
        }
        return from;
    }

    function close() {
        if (!opened) return;
        opened = false;
        origin = undefined;
        onOpenChange?.(false);
        onDismiss?.();
        focus.restore();
    }
</script>

<dialog bind:this={dialog} class="milo-native-overlay" class:sheet role={alert ? "alertdialog" : undefined}
    aria-label={titleId ? undefined : title} aria-labelledby={titleId} aria-describedby={descriptionId}
    aria-busy={busy || undefined}
    onclose={() => { if (!dialog.open && opened) close(); }}
    oncancel={(event) => { event.preventDefault(); if (!busy) dismiss(); }}
    onkeydown={(event) => { if (event.key === "Escape") event.stopPropagation(); }}
    onpointerdown={(event) => {
        outside = event.target === dialog;
    }}
    onclick={(event) => {
        if (outside && event.target === dialog && !busy) {
            const rect = dialog.getBoundingClientRect();
            if (event.clientX < rect.left || event.clientX > rect.right || event.clientY < rect.top || event.clientY > rect.bottom) dismiss();
        }
        outside = false;
    }}>
    <div class="content">{@render children()}</div>
</dialog>

<style>
    .milo-native-overlay {
        box-sizing: border-box;
        position: fixed;
        inset: 0;
        margin: auto;
        inline-size: min(calc(100% - var(--milo-space-8) * 2), 24rem);
        max-block-size: calc(var(--mobile-visible-height, 100dvh) - var(--milo-space-8) * 2);
        padding: var(--milo-space-8);
        overflow: auto;
        overscroll-behavior: contain;
        color: var(--foreground);
        background: var(--popover);
        border: var(--milo-border-width) solid var(--border);
        border-radius: var(--milo-radius-surface);
    }
    .milo-native-overlay::backdrop { background: var(--milo-native-scrim); }
    .sheet {
        inset: auto var(--mobile-right, env(safe-area-inset-right, 0px)) var(--mobile-obscured-bottom, 0px) var(--mobile-left, env(safe-area-inset-left, 0px));
        margin: 0 auto;
        inline-size: min(calc(100% - var(--mobile-left, env(safe-area-inset-left, 0px)) - var(--mobile-right, env(safe-area-inset-right, 0px))), 32rem);
        padding-inline: var(--milo-space-8);
        padding-block-end: max(var(--milo-space-8), var(--mobile-bottom, env(safe-area-inset-bottom, 0px)));
    }
    .content { display: grid; gap: var(--milo-space-4); min-inline-size: 0; overflow-wrap: anywhere; }
    :global(html:has(dialog.milo-native-overlay[open])) { overflow: hidden; }
</style>
