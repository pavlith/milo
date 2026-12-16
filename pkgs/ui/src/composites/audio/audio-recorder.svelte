<script lang="ts">
    import { LoaderCircle, Mic, Square, X } from "@lucide/svelte";
    import Button from "../../components/button/button.svelte";

    let { phase, disabled = false, startLabel, unavailableLabel, finishLabel, cancelLabel, start, finish, cancel }: {
        phase: "idle" | "permission" | "recording" | "transcribing";
        disabled?: boolean;
        startLabel: string; unavailableLabel: string; finishLabel: string; cancelLabel: string;
        start: () => void; finish: () => void; cancel: () => void;
    } = $props();
</script>

{#if phase === "recording"}
    <Button type="button" size="icon-sm" variant="outline" class="rounded-full" title={finishLabel}
        aria-label={finishLabel} onclick={finish}><Square aria-hidden="true" /></Button>
{:else if phase !== "idle"}
    <LoaderCircle class="size-4 animate-spin motion-reduce:animate-none" aria-hidden="true" />
{:else}
    <Button type="button" size="icon-sm" variant="ghost" title={disabled ? unavailableLabel : startLabel}
        aria-label={startLabel} {disabled} onclick={start}><Mic aria-hidden="true" /></Button>
{/if}
{#if phase !== "idle"}
    <Button type="button" size="icon-sm" variant="ghost" title={cancelLabel} aria-label={cancelLabel}
        onclick={cancel}><X aria-hidden="true" /></Button>
{/if}
