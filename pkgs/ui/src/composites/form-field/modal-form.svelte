<script lang="ts">
    import type { Snippet } from "svelte";
    import SettingsContent from "../settings/settings-content.svelte";
    import ModalFooter from "../modal-footer.svelte";
    import ModalBody from "../modal-body.svelte";
    import { Button } from "../../components/button/index.ts";
    import Toolbar from "../toolbar/toolbar.svelte";

    let { children, focus, fallback, feedback, submit, cancel, saveLabel, cancelLabel, disabled, busy, actions, variant = "modal" }: {
        children: Snippet;
        focus?: string;
        fallback?: string;
        feedback?: Snippet;
        submit: (event: SubmitEvent) => void;
        cancel?: (event: MouseEvent & { currentTarget: HTMLElement }) => void;
        saveLabel: string;
        cancelLabel?: string;
        disabled: boolean;
        busy: boolean;
        actions?: Snippet;
        variant?: "modal" | "editor" | "settings";
    } = $props();
</script>

{#snippet controls()}
    {#if cancel && cancelLabel}<Button type="button" variant="outline" disabled={busy} onclick={cancel}>{cancelLabel}</Button>{/if}
    <Button type="submit" variant="primary" loading={busy} {disabled}>{saveLabel}</Button>
    {@render actions?.()}
{/snippet}

<form data-slot={variant === "modal" ? "modal-form" : "entity-form"} class:modal={variant !== "editor"} onsubmit={submit} aria-busy={busy || undefined}>
    {#if variant === "modal"}
        <ModalBody>{@render children()}</ModalBody>
        <ModalFooter>
            {#if feedback}<div class="feedback">{@render feedback()}</div>{/if}
            {@render controls()}
        </ModalFooter>
    {:else if variant === "settings"}
        <SettingsContent {focus} {fallback}>{@render children()}</SettingsContent>
        <ModalFooter>
            {@render feedback?.()}
            {@render controls()}
        </ModalFooter>
    {:else}
        {@render children()}
        <Toolbar>
            {#if feedback}<div class="feedback">{@render feedback()}</div>{/if}
            {@render controls()}
        </Toolbar>
    {/if}
</form>

<style>
    form { display: flex; flex-direction: column; min-inline-size: 0; gap: var(--milo-space-4); }
    form.modal { block-size: 100%; min-block-size: 0; flex: 1; gap: 0; overflow: hidden; }
    .feedback { flex-basis: 100%; min-inline-size: 0; }
</style>
