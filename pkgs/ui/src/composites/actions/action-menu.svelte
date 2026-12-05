<script module lang="ts">
    import type { Snippet } from "svelte";

    export interface LocalAction {
        id: string;
        label: string;
        icon?: Snippet;
        disabled?: boolean;
        destructive?: boolean;
        shortcut?: string;
        pressed?: boolean;
        run: (origin?: HTMLElement) => void | Promise<void>;
    }

    export interface ActionGroup {
        id: string;
        label?: string;
        actions: readonly LocalAction[];
    }
</script>

<script lang="ts">
    import { tick } from "svelte";
    import Button from "../../components/button/button.svelte";
    import NativeOverlay from "./native-overlay.svelte";

    let { label, context, closeLabel, groups, sheet, fallback }: {
        label: string;
        context?: string;
        closeLabel: string;
        groups: readonly ActionGroup[];
        sheet?: boolean;
        fallback?: () => HTMLElement | undefined;
    } = $props();

    let overlay: NativeOverlay;
    export function show(origin?: HTMLElement) {
        void tick().then(() => overlay?.show(origin));
    }
</script>

<NativeOverlay bind:this={overlay} title={context ? label + ": " + context : label} {sheet} {fallback}>
    {#if context}<strong>{context}</strong>{/if}
    {#each groups as group (group.id)}
        <div class="actions" role="group" aria-label={group.label}>
            {#each group.actions as action (action.id)}
                <Button variant={action.destructive ? "destructive" : "outline"} disabled={action.disabled}
                    aria-pressed={action.pressed} onclick={() => {
                        const origin = overlay.dismiss();
                        void action.run(origin);
                    }}>
                    {@render action.icon?.()}
                    <span>{action.label}</span>
                    {#if action.shortcut}<kbd>{action.shortcut}</kbd>{/if}
                </Button>
            {/each}
        </div>
    {/each}
    <Button variant="ghost" onclick={() => overlay.dismiss()}>{closeLabel}</Button>
</NativeOverlay>

<style>
    .actions { display: grid; gap: var(--milo-space-2); }
    .actions + .actions { border-block-start: var(--milo-border-width) solid var(--border); padding-block-start: var(--milo-space-4); }
    .actions :global(button) { justify-content: flex-start; text-align: start; white-space: normal; }
    kbd { margin-inline-start: auto; }
</style>
