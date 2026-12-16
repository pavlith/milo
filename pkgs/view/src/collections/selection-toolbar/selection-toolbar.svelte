<script lang="ts">
    import type { Snippet } from "svelte";
    import { Button, type ButtonVariant } from "@milo-platform/ui/button";
    import { Toolbar } from "@milo-platform/ui/toolbar";

    let { label, count, limit, selectedLabel, selectLabel, clearLabel, selectPage, clear, disabled, busy,
        pageAvailable = true, variant = "outline", actions, custom }: {
        label: string;
        count: number;
        limit?: number;
        selectedLabel: (count: number) => string;
        selectLabel: string;
        clearLabel: string;
        selectPage: () => void;
        clear: () => void;
        disabled?: boolean;
        busy?: boolean;
        pageAvailable?: boolean;
        variant?: ButtonVariant;
        actions: Snippet<[boolean]>;
        custom?: Snippet<[boolean]>;
    } = $props();

    let blocked = $derived(!!(disabled || busy));
    let unavailable = $derived(blocked || !count);
</script>

<Toolbar aria-label={label} {busy} class="view-selection-toolbar">
    <span role="status">{selectedLabel(count)}{#if limit !== undefined} / {limit}{/if}</span>
    <Button {variant} disabled={blocked || !pageAvailable} onclick={selectPage}>{selectLabel}</Button>
    <Button {variant} disabled={unavailable} onclick={clear}>{clearLabel}</Button>
    {@render actions(unavailable)}
    {@render custom?.(unavailable)}
</Toolbar>

<style>
    :global(.view-selection-toolbar) { padding: var(--milo-space-3); border-radius: var(--milo-radius-control); background: var(--muted); }
</style>
