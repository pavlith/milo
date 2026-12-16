<!-- Adapted from the shadcn-svelte AI Elements Prompt Input composition. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import { ArrowUp, Square } from "@lucide/svelte";
    import * as InputGroup from "../../components/input-group/index.js";
    import Button from "../../components/button/button.svelte";

    let { value = $bindable(""), label, sendLabel, stopLabel, disabled = false, active = false, submit, stop, controls }: {
        value: string; label: string; sendLabel: string; stopLabel: string; disabled?: boolean; active?: boolean;
        submit: () => void; stop: () => void; controls?: Snippet;
    } = $props();
    let form: HTMLFormElement;

    function send(event: SubmitEvent) {
        event.preventDefault();
        if (!disabled && !active && value.trim()) submit();
    }
</script>

<form bind:this={form} onsubmit={send} class="composer" data-slot="prompt-input">
    <InputGroup.Root class="min-w-0">
        <InputGroup.Textarea bind:value aria-label={label} placeholder={label} maxlength={4000} rows={3}
            disabled={disabled || active}
            onkeydown={(event) => {
                if (event.key === "Enter" && !event.shiftKey && !event.isComposing && !event.altKey && !event.ctrlKey && !event.metaKey) {
                    event.preventDefault();
                    if (!disabled && !active && value.trim()) form.requestSubmit();
                }
            }} />
        <InputGroup.Addon align="block-end" class="flex-wrap gap-1">
            {@render controls?.()}
            <div class="ml-auto">
                {#if active}
                    <Button size="icon-xs" variant="outline" aria-label={stopLabel} title={stopLabel} onclick={stop}>
                        <Square aria-hidden="true" />
                    </Button>
                {:else}
                    <Button type="submit" size="icon-xs" aria-label={sendLabel} title={sendLabel} disabled={disabled || !value.trim()}>
                        <ArrowUp aria-hidden="true" />
                    </Button>
                {/if}
            </div>
        </InputGroup.Addon>
    </InputGroup.Root>
</form>

<style>
    .composer { flex: none; padding: var(--milo-space-4); border-block-start: var(--milo-border-width) solid var(--border); }
</style>
