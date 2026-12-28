<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { createForm, ModalForm } from "@milo-platform/ui/form-field";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { AudioDeviceSelect, AudioLevel } from "@milo-platform/ui/audio";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { SettingsChoice, SettingsGroup, SettingsRow, SettingsToggle } from "@milo-platform/ui/settings";
    import type { SettingsPageProps } from "@pavlith/ide/runtime/contributions";
    import { t } from "$lib/i18n";
    import { audioAPI } from "$lib/platform/desktop/audio";
    import type { Config, LocalEngines, ModelInfo, ProviderSpec } from "../../../../bindings/github.com/pavlith/milo/services/audio/models";
    import { agentAPI } from "$lib/platform/desktop/agent";
    import LocalModels from "./models.svelte";
    import { audioState, refreshAudio } from "./state";
    import { audioSupport, listAudioDevices, mediaDevices, microphonePermission, monitorLevel, openMicrophone, outputDevice, stopStream } from "./devices";

    let { section, group, active = true, setStatus }: SettingsPageProps = $props();
    function audioForm(initial: Config) {
        const fields = (Object.keys(initial) as (keyof Config)[]).map(id => ({
            id, name: id, defaultValue: initial[id],
        }));
        let saved = initial;
        return createForm<Config>(fields, initial, "explicit", async patch => {
            const next = { ...saved, ...patch };
            await audioAPI.savePreferences(next);
            saved = next;
        });
    }
    let form = $state<ReturnType<typeof audioForm>>();
    const config = $derived(form?.values);
    let engines = $state<LocalEngines>();
    let models = $state.raw<ModelInfo[]>([]);
    let localChat = $state(false);
    let providers = $state.raw<ProviderSpec[]>([]);
    let devices = $state.raw<Awaited<ReturnType<typeof listAudioDevices>>>({ inputs: [], outputs: [] });
    let permission = $state("unknown");
    let status = $state("");
    let storing = $state(false);
    const busy = $derived(storing || !!form?.saving);
    let probe = $state("openai");
    let secret = $state("");
    let checking = $state(false);
    let level = $state(0);
    let testInput = $state<AbortController>();
    let testOutput = $state<HTMLAudioElement>();
    $effect(() => {
        const dirty = !!form?.dirty() || !!secret;
        const pending = busy;
        untrack(() => setStatus?.(dirty, pending));
    });
    $effect(() => {
        if (!active) { testInput?.abort(); testOutput?.pause(); }
    });
    let mounted = false;
    const support = audioSupport();
    const constraints = ["EchoCancellation", "NoiseSuppression", "AutoGainControl"] as const;
    const credentialProviders = $derived(providers.filter(p => p.ID === "openai" || p.ID === "compatible"));

    async function refreshDevices() {
        try {
            const found = await listAudioDevices();
            const access = await microphonePermission();
            if (mounted) { devices = found; permission = access; }
        } catch { if (mounted) status = "audio.deviceError"; }
    }

    async function reloadModels() {
        try {
            const found = await audioAPI.models();
            if (mounted) models = found ?? [];
            await refreshAudio();
        } catch { if (mounted) status = "audio.modelError"; }
    }

    onMount(() => {
        mounted = true;
        void Promise.all([audioAPI.preferences(), audioAPI.providers(), refreshAudio()])
            .then(([value, registry]) => { if (mounted) { form = audioForm(value); providers = registry ?? []; } })
            .catch(() => { if (mounted) status = "audio.error"; });
        void reloadModels();
        void audioAPI.localEngines().then(value => { if (mounted) engines = value; }).catch(() => {});
        void agentAPI.localAPI().then(value => { if (mounted) localChat = value; }).catch(() => {});
        void refreshDevices();
        const media = mediaDevices();
        media?.addEventListener?.("devicechange", refreshDevices);
        return () => {
            mounted = false;
            media?.removeEventListener?.("devicechange", refreshDevices);
            testInput?.abort();
            testOutput?.pause();
            if (testOutput) { testOutput.removeAttribute("src"); testOutput.load(); }
        };
    });

    async function save() {
        if (!form || busy || !form.dirty()) return;
        status = "";
        if (!await form.save()) { status = "audio.error"; return; }
        try { await refreshAudio(); status = "audio.saved"; }
        catch { status = "audio.error"; }
    }

    function cancel() {
        form?.reset();
        secret = "";
        status = "";
    }

    async function credential(remove: boolean) {
        if (!config || busy || (!remove && !secret.trim())) return;
        const key = remove ? "" : secret;
        secret = "";
        storing = true;
        status = "";
        try {
            await audioAPI.storeCredential(probe, config.Endpoint, key);
            await refreshAudio();
            status = "audio.saved";
        } catch { status = "audio.vaultError"; }
        finally { storing = false; }
    }

    async function diagnose() {
        checking = true;
        status = "";
        try { status = "audio.status." + await audioAPI.probe(probe); }
        catch { status = "audio.probeFailed"; }
        finally { checking = false; }
    }

    async function microphoneTest() {
        if (testInput) { testInput.abort(); return; }
        if (!config) return;
        status = "";
        const run = new AbortController();
        testInput = run;
        let context: AudioContext | undefined;
        let stream: MediaStream | undefined;
        let cleanup: (() => void) | undefined;
        const timeout = setTimeout(() => run.abort(), 15000);
        const ended = () => { status = "audio.deviceError"; run.abort(); };
        try {
            if (support.level) {
                context = new AudioContext();
                void context.resume().catch(() => {});
            }
            stream = await openMicrophone(run.signal, config);
            void refreshDevices();
            for (const track of stream.getTracks()) track.addEventListener("ended", ended);
            if (context) cleanup = monitorLevel(context, stream, value => { level = value; });
            if (!run.signal.aborted) {
                await new Promise<void>(resolve => run.signal.addEventListener("abort", () => resolve(), { once: true }));
            }
        } catch { if (!run.signal.aborted) status = "audio.deviceError"; }
        finally {
            clearTimeout(timeout);
            cleanup?.();
            if (stream) {
                for (const track of stream.getTracks()) track.removeEventListener("ended", ended);
                stopStream(stream);
            }
            void context?.close().catch(() => {});
            if (testInput === run) testInput = undefined;
        }
    }

    async function playbackTest() {
        if (!config || testOutput) return;
        status = "";
        const context = new AudioContext();
        const element = new Audio();
        testOutput = element;
        const tone = context.createOscillator();
        const gain = context.createGain();
        const destination = context.createMediaStreamDestination();
        tone.frequency.value = 440;
        gain.gain.value = config.Volume * 0.1;
        tone.connect(gain).connect(destination);
        element.srcObject = destination.stream;
        const output = config.Output;
        try {
            await Promise.all([context.resume(), outputDevice(element, output)]);
            if (!mounted) return;
            tone.start();
            tone.stop(context.currentTime + 0.5);
            await element.play();
            await new Promise<void>(resolve => setTimeout(resolve, 600));
        } catch { if (mounted) status = "audio.deviceError"; }
        finally {
            tone.disconnect();
            gain.disconnect();
            element.pause();
            element.srcObject = null;
            stopStream(destination.stream);
            void context.close().catch(() => {});
            if (testOutput === element) testOutput = undefined;
        }
    }

    const choices = (capability: "STT" | "TTS" | "Realtime") => [
        { value: "none", label: $t("audio.provider.none") },
        ...providers.filter(p => p[capability]).map(p => ({ value: p.ID, label: $t("audio.provider." + p.ID) })),
    ];
</script>

{#snippet field(key: "Endpoint" | "STTModel" | "TTSModel" | "Voice" | "RealtimeModel" | "Language", max = 200)}
    {#if config}
        {@const draft = config}
        <SettingsRow fieldID={key}>
            <label for={"audio-" + key}>{$t("audio.field." + key)}</label>
            {#snippet actions()}
                <Input id={"audio-" + key} maxlength={max} bind:value={draft[key]} disabled={busy} />
            {/snippet}
        </SettingsRow>
    {/if}
{/snippet}

{#snippet diagnostic(kind: "Transcription" | "Speech" | "Realtime")}
    {@const result = $audioState?.diagnostics[kind]}
    {#if result}
        <p class="text-sm text-muted-foreground">
            {$t("audio.status." + result.Status)}{result.Ready ? " · " + $t(result.Local ? "audio.local" : "audio.remote") : ""}
        </p>
    {/if}
{/snippet}

{#if config}
    {@const draft = config}
    <ModalForm variant="settings" focus={section} fallback={group} {busy} disabled={busy || !form?.dirty()} saveLabel={$t("audio.save")}
        cancelLabel={$t("system.cancel")} {cancel} submit={event => { event.preventDefault(); void save(); }}>
        {#snippet feedback()}
            {#if status}<InlineStatus tone={status === "audio.error" || status === "audio.vaultError" ? "error" : undefined} message={$t(status)} />{/if}
        {/snippet}
        <SettingsGroup fieldID="general" title={$t("audio.section.general")}>
            <SettingsToggle fieldID="Enabled" label={$t("audio.enabled")} checked={config.Enabled} disabled={busy}
                change={value => { if (config) config.Enabled = value; }} />
            {@render field("Endpoint", 1024)}
            <SettingsChoice fieldID="credentials" label={$t("audio.credentials")} value={probe}
                options={credentialProviders.map(p => ({ value: p.ID, label: $t("audio.provider." + p.ID) }))}
                disabled={busy} change={value => { probe = value; secret = ""; }} />
            <SettingsRow fieldID="key">
                <label for="audio-key">{$t("audio.key")}</label>
                {#snippet actions()}
                    <Input id="audio-key" type="password" maxlength={1024} autocomplete="off" disabled={busy} bind:value={secret} />
                {/snippet}
            </SettingsRow>
            <div class="flex flex-wrap gap-2">
                <Button type="button" size="sm" variant="outline" disabled={busy || !secret.trim()} onclick={() => void credential(false)}>{$t("audio.storeKey")}</Button>
                <Button type="button" size="sm" variant="outline" disabled={busy} onclick={() => void credential(true)}>{$t("audio.removeKey")}</Button>
                <Button type="button" size="sm" variant="outline" disabled={busy || checking} onclick={() => void diagnose()}>{$t("audio.probe")}</Button>
            </div>
        </SettingsGroup>
        <SettingsGroup fieldID="input" title={$t("audio.section.input")}>
            {#if support.capture}
                {#if support.input && support.enumerate}
                    <AudioDeviceSelect fieldID="Input" label={$t("audio.microphone")} defaultLabel={$t("audio.systemDevice")}
                        deviceLabel={index => $t("audio.device", index)} missingLabel={$t("audio.missingDevice")} devices={devices.inputs}
                        value={config.Input} disabled={busy} change={value => { if (config) config.Input = value; }} />
                {/if}
                <p class="text-sm text-muted-foreground">{$t("audio.permission." + permission)}</p>
                {#each constraints as key (key)}
                    {#if support[key]}
                        <SettingsToggle fieldID={key} label={$t("audio.field." + key)} checked={config[key]} disabled={busy}
                            change={value => { if (config) config[key] = value; }} />
                    {/if}
                {/each}
                {#if !support.input || constraints.some(key => !support[key])}
                    <p class="text-sm text-muted-foreground">{$t("audio.inputLimited")}</p>
                {/if}
                <Button type="button" size="sm" variant="outline" class="w-fit" onclick={() => void microphoneTest()}>
                    {$t(testInput ? "audio.stopTest" : "audio.testMic")}
                </Button>
                {#if testInput && support.level}<AudioLevel {level} label={$t("audio.level")} />{/if}
            {:else}<p class="text-sm text-muted-foreground">{$t("agent.microphoneUnsupported")}</p>{/if}
        </SettingsGroup>
        <SettingsGroup fieldID="output" title={$t("audio.section.output")}>
            {#if support.output && support.enumerate}
                <AudioDeviceSelect fieldID="Output" label={$t("audio.speaker")} defaultLabel={$t("audio.systemDevice")}
                    deviceLabel={index => $t("audio.device", index)} missingLabel={$t("audio.missingDevice")} devices={devices.outputs}
                    value={config.Output} disabled={busy} change={value => { if (config) config.Output = value; }} />
            {:else}<p class="text-sm text-muted-foreground">{$t("audio.outputLimited")}</p>{/if}
            <SettingsRow fieldID="Volume">
                <label for="audio-volume">{$t("audio.volume")}</label>
                {#snippet actions()}<input type="range" id="audio-volume" min="0" max="1" step=".05" bind:value={draft.Volume} disabled={busy} />{/snippet}
            </SettingsRow>
            <SettingsChoice fieldID="Rate" label={$t("audio.rate")} value={String(config.Rate)} disabled={busy}
                options={[0.5, 0.75, 1, 1.25, 1.5, 1.75, 2].map(rate => ({ value: String(rate), label: rate + "×" }))}
                change={value => { if (config) config.Rate = Number(value); }} />
            {#if support.level}
                <Button type="button" size="sm" variant="outline" class="w-fit" disabled={!!testOutput} onclick={() => void playbackTest()}>{$t("audio.testOutput")}</Button>
            {/if}
        </SettingsGroup>
        <SettingsGroup fieldID="stt" title={$t("audio.section.stt")}>
            <SettingsChoice fieldID="STT" label={$t("audio.providerLabel")} value={config.STT} options={choices("STT")} disabled={busy}
                change={value => { if (config) config.STT = value; }} />
            {#if config.STT === "whisper"}
                <SettingsChoice fieldID="STTModel" label={$t("audio.field.STTModel")} value={config.STTModel}
                    options={[{ value: "", label: $t("audio.chooseModel") }, ...models.map(model => ({ value: model.ID, label: "Whisper " + model.ID }))]}
                    disabled={busy} change={value => { if (config) config.STTModel = value; }} />
            {:else if config.STT !== "none"}
                {@render field("STTModel")}
            {/if}
            {@render field("Language", 2)}
            {@render diagnostic("Transcription")}
            {#if engines && config.STT === "whisper"}
                <LocalModels {engines} {models} reload={reloadModels} />
            {/if}
        </SettingsGroup>
        <SettingsGroup fieldID="tts" title={$t("audio.section.tts")}>
            <SettingsChoice fieldID="TTS" label={$t("audio.providerLabel")} value={config.TTS} options={choices("TTS")} disabled={busy}
                change={value => { if (config) config.TTS = value; }} />
            {#if config.TTS === "espeak"}
                {#if !engines?.ESpeak}<p class="text-sm text-muted-foreground">{$t("audio.espeakInstall")}</p>{/if}
                <p class="text-sm text-muted-foreground">{$t("audio.espeakVoices")}</p>
                {@render field("Voice")}
            {:else if config.TTS !== "none"}
                {#if config.TTS === "openai"}<p class="text-sm text-muted-foreground">{$t("audio.openaiSpeechHint")}</p>{/if}
                {@render field("TTSModel")}
                {@render field("Voice")}
            {/if}
            {@render diagnostic("Speech")}
        </SettingsGroup>
        <SettingsGroup fieldID="conversation" title={$t("audio.section.conversation")}>
            <SettingsChoice fieldID="Realtime" label={$t("audio.providerLabel")} value={config.Realtime} options={choices("Realtime")} disabled={busy}
                change={value => { if (config) config.Realtime = value; }} />
            {#if config.Realtime === "openai"}
                <p class="text-sm text-muted-foreground">{$t("audio.openaiLiveHint")}</p>
                {@render field("RealtimeModel")}
            {:else if config.Realtime === "offline"}
                <p class="text-sm text-muted-foreground">{$t(localChat ? "audio.offlineHint" : "audio.offlineTextRequired")}</p>
            {/if}
            <SettingsToggle fieldID="AutoSpeak" label={$t("audio.autoSpeak")} checked={config.AutoSpeak} disabled={busy}
                change={value => { if (config) config.AutoSpeak = value; }} />
            {@render diagnostic("Realtime")}
        </SettingsGroup>
    </ModalForm>
{:else}
    <InlineStatus message={$t(status || "agent.thinking")} />
{/if}
