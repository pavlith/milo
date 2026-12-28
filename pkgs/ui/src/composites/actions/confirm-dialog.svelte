<script lang="ts">
    import Button from "../../components/button/button.svelte";
    import Toolbar from "../toolbar/toolbar.svelte";
    import InlineStatus from "../../feedback/inline-status/inline-status.svelte";
    import NativeOverlay from "./native-overlay.svelte";

    let { title, description, confirmLabel, cancelLabel, errorMessage, destructive, sheet, confirm, fallback, onOpenChange }: {
        title: string;
        description?: string;
        confirmLabel: string;
        cancelLabel: string;
        errorMessage: string;
        destructive?: boolean;
        sheet?: boolean;
        confirm: () => void | Promise<void>;
        fallback?: () => HTMLElement | undefined;
        onOpenChange?: (open: boolean) => void;
    } = $props();
    const id = $props.id();
    let overlay: NativeOverlay;
    let busy = $state(false);
    let failed = $state(false);

    export function show(origin?: HTMLElement) {
        if (busy) return;
        failed = false;
        overlay.show(origin);
    }

    async function submit() {
        if (busy) return;
        busy = true;
        failed = false;
        try {
            await confirm();
            overlay.dismiss();
        } catch {
            failed = true;
        } finally {
            busy = false;
        }
    }
</script>

<NativeOverlay bind:this={overlay} {title} titleId={id} descriptionId={description ? id + "-description" : undefined}
    {sheet} {fallback} {busy} {onOpenChange} alert>
    <h2 {id}>{title}</h2>
    {#if description}<p id={id + "-description"}>{description}</p>{/if}
    {#if failed}<InlineStatus tone="error" message={errorMessage} />{/if}
    <Toolbar>
        <Button variant="outline" disabled={busy} onclick={() => overlay.dismiss()}>{cancelLabel}</Button>
        <Button variant={destructive ? "destructive" : "default"} loading={busy} onclick={submit}>{confirmLabel}</Button>
    </Toolbar>
</NativeOverlay>

<style>
    h2, p { margin: 0; }
    h2 { font-size: var(--milo-font-size); font-weight: 600; }
</style>
