<script lang="ts">
    import { onMount } from "svelte";
    import { Play, Pause, Square, LoaderCircle } from "@lucide/svelte";
    import Button from "../../components/button/button.svelte";

    let { src, label, playLabel, pauseLabel, stopLabel, seekLabel, loadingLabel, errorLabel, onStop, onEnded, onError, prepare, volume = 1, rate = 1, autoplay = true }: {
        src: string; label: string; playLabel: string; pauseLabel: string; stopLabel: string;
        seekLabel: string; loadingLabel: string; errorLabel: string; onStop: () => void; onEnded?: () => void; onError?: () => void;
        prepare?: (element: HTMLAudioElement) => Promise<void>; volume?: number; rate?: number; autoplay?: boolean;
    } = $props();

    let audio: HTMLAudioElement | undefined;
    let preparing: Promise<void> | undefined;
    let playing = $state(false);
    let loading = $state(true);
    let failed = $state(false);
    let position = $state(0);
    let duration = $state(0);

    function time(seconds: number) {
        const whole = Math.max(0, Math.floor(seconds));
        return Math.floor(whole / 60) + ":" + String(whole % 60).padStart(2, "0");
    }

    async function play() {
        const element = audio;
        if (!element || failed) return;
        try {
            await preparing;
            if (audio !== element || failed) return;
            if (element.ended) element.currentTime = 0;
            await element.play();
        } catch {
            // Some WebViews require a fresh click after asynchronous synthesis.
            // Keep the playable audio available instead of treating this as failure.
            if (audio === element) playing = false;
        }
    }

    function seek(value: number) {
        if (!audio || !duration || !Number.isFinite(value)) return;
        audio.currentTime = Math.max(0, Math.min(duration, value));
        position = audio.currentTime;
    }

    onMount(() => {
        const element = new Audio();
        audio = element;
        const metadata = () => {
            duration = Number.isFinite(element.duration) && element.duration > 0 ? element.duration : 0;
            loading = false;
        };
        const progress = () => { position = Number.isFinite(element.currentTime) ? element.currentTime : 0; };
        const started = () => { playing = true; loading = false; };
        const paused = () => { playing = false; };
        const error = () => { failed = true; loading = false; playing = false; onError?.(); };
        element.addEventListener("loadedmetadata", metadata);
        element.addEventListener("durationchange", metadata);
        element.addEventListener("timeupdate", progress);
        element.addEventListener("play", started);
        element.addEventListener("pause", paused);
        const ended = () => { paused(); onEnded?.(); };
        element.addEventListener("ended", ended);
        element.addEventListener("error", error);
        element.preload = "auto";
        element.src = src;
        element.volume = volume;
        element.playbackRate = rate;
        preparing = prepare?.(element).catch(error);
        if (autoplay) void play();
        return () => {
            audio = undefined;
            element.removeEventListener("loadedmetadata", metadata);
            element.removeEventListener("durationchange", metadata);
            element.removeEventListener("timeupdate", progress);
            element.removeEventListener("play", started);
            element.removeEventListener("pause", paused);
            element.removeEventListener("ended", ended);
            element.removeEventListener("error", error);
            element.pause();
            element.removeAttribute("src");
            element.load();
        };
    });
</script>

<div class="audio-player" role="group" aria-label={label} data-slot="audio-player">
    <div class="audio-controls">
        <Button size="icon-sm" variant="ghost" aria-label={playing ? pauseLabel : playLabel}
            title={playing ? pauseLabel : playLabel} disabled={failed}
            onclick={() => { if (playing) audio?.pause(); else void play(); }}>
            {#if playing}<Pause aria-hidden="true" />{:else}<Play aria-hidden="true" />{/if}
        </Button>
        <input type="range" min="0" max={duration || 1} step="0.1" value={position}
            disabled={!duration || failed} aria-label={seekLabel} aria-valuetext={time(position) + " / " + time(duration)}
            oninput={(event) => seek(event.currentTarget.valueAsNumber)} />
        <span class="time">{time(position)} / {time(duration)}</span>
        <Button size="icon-xs" variant="ghost" aria-label={stopLabel} title={stopLabel} onclick={onStop}>
            <Square aria-hidden="true" />
        </Button>
    </div>
    {#if failed}<p class="text-destructive" role="alert">{errorLabel}</p>
    {:else if loading}<p role="status" class="loading"><LoaderCircle class="size-3 animate-spin" aria-hidden="true" />{loadingLabel}</p>{/if}
</div>

<style>
    .audio-player { display: grid; min-inline-size: 0; gap: var(--milo-space-2); padding: var(--milo-space-2); border: var(--milo-border-width) solid var(--border); border-radius: var(--milo-radius-control); font-size: var(--milo-text-caption); }
    .audio-controls { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-2); }
    input { flex: 1 1 3rem; min-inline-size: 0; accent-color: var(--primary); }
    .time { white-space: nowrap; color: var(--muted-foreground); font-variant-numeric: tabular-nums; }
    .loading { display: flex; align-items: center; gap: var(--milo-space-2); color: var(--muted-foreground); }
</style>
