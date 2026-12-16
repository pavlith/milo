<!-- Adapted from the shadcn-svelte AI Elements Prompt Input composition. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import { ArrowUp, Square } from "@lucide/svelte";
    import * as InputGroup from "../../components/input-group/index.js";
    import Button from "../../components/button/button.svelte";

    let { value = $bindable(""), label, sendLabel, stopLabel, disabled = false, active = false, submit, stop, controls, trailingControls }: {
        value: string; label: string; sendLabel: string; stopLabel: string; disabled?: boolean; active?: boolean;
        submit: () => void; stop: () => void; controls?: Snippet; trailingControls?: Snippet;
    } = $props();
    let form: HTMLFormElement;

    function send(event: SubmitEvent) {
        event.preventDefault();
        if (!disabled && !active && value.trim()) submit();
    }
</script>

<form bind:this={form} onsubmit={send} class="composer" data-slot="prompt-input">
    <InputGroup.Root class="min-w-0">
        <InputGroup.Textarea bind:value aria-label={label} placeholder={label} maxlength={4000} rows={1}
            disabled={disabled || active}
            onkeydown={(event) => {
                if (event.key === "Enter" && !event.shiftKey && !event.isComposing && !event.altKey && !event.ctrlKey && !event.metaKey) {
                    event.preventDefault();
                    if (!disabled && !active && value.trim()) form.requestSubmit();
                }
            }} />
        <InputGroup.Addon align="block-end" class="flex-wrap gap-1">
            {@render controls?.()}
            <div class="ml-auto flex items-center gap-1">
                {@render trailingControls?.()}
                {#if active}
                    <Button size="icon-sm" class="rounded-full" variant="outline" aria-label={stopLabel} title={stopLabel} onclick={stop}>
                        <Square aria-hidden="true" />
                    </Button>
                {:else}
                    <Button type="submit" size="icon-sm" class="rounded-full" aria-label={sendLabel} title={sendLabel} disabled={disabled || !value.trim()}>
                        <ArrowUp aria-hidden="true" />
                    </Button>
                {/if}
            </div>
        </InputGroup.Addon>
    </InputGroup.Root>
</form>

<style>
    .composer { flex: none; padding: var(--milo-space-4); }
    .composer :global([data-slot="input-group"]) {
        border-radius: calc(var(--milo-radius-control) * 2);
    }
    .composer :global(textarea[data-slot="input-group-control"]) {
        field-sizing: content;
        min-block-size: var(--milo-control);
        max-block-size: 9rem;
        overflow-y: auto;
    }
</style>
