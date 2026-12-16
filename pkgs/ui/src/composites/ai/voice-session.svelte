<script lang="ts">
    import { Mic, MicOff, SkipForward } from "@lucide/svelte";
    import Button from "../../components/button/button.svelte";
    import AudioWaveform from "../audio/audio-waveform.svelte";
    let { label, level, capturing, partial = "", muteLabel, interruptLabel, toggleMute, interrupt }: {
        label: string; level: number; capturing: boolean; partial?: string; muteLabel: string; interruptLabel: string;
        toggleMute?: () => void; interrupt?: () => void;
    } = $props();
</script>

<div class="flex min-w-0 items-center gap-2 px-4 py-1 text-xs">
    <AudioWaveform {level} active={capturing} />
    <div class="min-w-0 flex-1">
        <p role="status">{label}</p>
        {#if partial}<p class="truncate text-muted-foreground" dir="auto" title={partial}>{partial}</p>{/if}
    </div>
    {#if toggleMute}
        <Button type="button" size="icon-xs" variant="ghost" title={muteLabel} aria-label={muteLabel} onclick={toggleMute}>
            {#if capturing}<MicOff aria-hidden="true" />{:else}<Mic aria-hidden="true" />{/if}
        </Button>
    {/if}
    {#if interrupt}
        <Button type="button" size="icon-xs" variant="ghost" title={interruptLabel} aria-label={interruptLabel} onclick={interrupt}>
            <SkipForward aria-hidden="true" />
        </Button>
    {/if}
</div>
