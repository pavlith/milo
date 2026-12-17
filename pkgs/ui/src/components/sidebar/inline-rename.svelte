<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import { Input } from "../input/index.ts";
    let {
        value,
        label,
        errorLabel,
        valid,
        save,
        cancel,
    }: {
        value: string;
        label: string;
        errorLabel: string;
        valid: (value: string) => boolean;
        save: (value: string) => Promise<void>;
        cancel: () => void;
    } = $props();
    let draft = $state(untrack(() => value));
    let busy = $state(false),
        failed = $state(false);
    let element: HTMLInputElement | null = $state(null);
    onMount(() => {
        element?.focus();
        element?.select();
    });
    async function commit() {
        if (busy) return;
        if (!valid(draft)) {
            failed = true;
            return;
        }
        busy = true;
        failed = false;
        try {
            await save(draft);
        } catch {
            failed = true;
        } finally {
            busy = false;
        }
        if (failed) {
            await tick();
            element?.focus();
        }
    }
</script>

<div class="min-w-0 flex-1">
    <Input
        class="h-[var(--milo-menu-row)] px-1 py-0"
        bind:ref={element}
        bind:value={draft}
        aria-label={label}
        aria-invalid={failed}
        disabled={busy}
        onkeydown={(event) => {
            event.stopPropagation();
            if (event.key === "Enter") {
                event.preventDefault();
                void commit();
            }
            if (event.key === "Escape" && !busy) {
                event.preventDefault();
                cancel();
            }
        }}
    />
    {#if failed}<span role="alert" class="text-destructive text-xs">{errorLabel}</span>{/if}
</div>
