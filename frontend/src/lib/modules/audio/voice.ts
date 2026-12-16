import { audioAPI } from "$lib/platform/desktop/audio";
import type { Config } from "../../../../bindings/github.com/pavlith/milo/services/audio/models";
import { openMicrophone, outputDevice, stopStream } from "./devices";
import workletURL from "./pcm-worklet.js?url";

export const voiceAvailable = () => typeof AudioContext !== "undefined" && typeof AudioWorkletNode !== "undefined";
const rate = 24000;
const frameBytes = 4800;

export type VoicePhase = "connecting" | "listening" | "recognizing" | "working" | "approval" | "speaking" | "muted";
type Publish = (phase: VoicePhase, level?: number, partial?: string) => void;

function encodePCM(pcm: Int16Array) {
    const bytes = new Uint8Array(frameBytes);
    const view = new DataView(bytes.buffer);
    for (let i = 0; i < pcm.length; i++) view.setInt16(i * 2, pcm[i], true);
    return btoa(String.fromCharCode(...bytes));
}

export function createVoiceAudio() {
    const context = new AudioContext();
    const ready = Promise.all([context.resume(), context.audioWorklet.addModule(workletURL)]);
    // Connection and permission are user-initiated independently of module loading.
    void ready.catch(() => {});
    return {
        context, ready,
        close: () => { void context.close().catch(() => {}); },
    };
}

type VoiceAudio = ReturnType<typeof createVoiceAudio>;

export async function voiceTurn(audio: VoiceAudio, config: Config, signal: AbortSignal, publish: Publish) {
    const controller = new AbortController();
    const abort = () => controller.abort(signal.reason);
    if (signal.aborted) abort();
    signal.addEventListener("abort", abort, { once: true });
    const turn = controller.signal;
    let stream: MediaStream | undefined;
    let source: MediaStreamAudioSourceNode | undefined;
    let node: AudioWorkletNode | undefined;
    let id: string | undefined;
    let timeout: ReturnType<typeof setTimeout> | undefined;
    const lost = () => controller.abort(Error("device"));
    const releaseCapture = () => {
        source?.disconnect();
        if (node) {
            node.port.onmessage = null;
            node.port.close();
            node.disconnect();
        }
        if (stream) {
            for (const track of stream.getTracks()) track.removeEventListener("ended", lost);
            stopStream(stream);
        }
        source = node = stream = undefined;
    };
    try {
        publish("connecting");
        timeout = setTimeout(() => controller.abort(Error("timeout")), 60_000);
        stream = await openMicrophone(turn, config);
        for (const track of stream.getTracks()) track.addEventListener("ended", lost);
        await audio.ready;
        turn.throwIfAborted();
        const session = await audioAPI.startVoice();
        id = session;
        const connected = await audioAPI.readStream(session, turn);
        let event = connected;
        while (event.Type === "waiting") event = await audioAPI.readStream(session, turn);
        if (event.Type !== "ready") throw Error("connection");
        turn.throwIfAborted();
        source = audio.context.createMediaStreamSource(stream);
        node = new AudioWorkletNode(audio.context, "milo-pcm", { numberOfOutputs: 0, channelCount: 1, channelCountMode: "explicit" });
        let speaking = false;
        let consecutive = 0;
        let silence = 0;
        let frames = 0;
        let waiting = 0;
        let queued = 0;
        let sending = Promise.resolve();
        let partial = "";
        const preRoll: Int16Array[] = [];
        function send(pcm: Int16Array) {
            if (++queued > 12) { controller.abort(Error("buffer")); return; }
            sending = sending.then(async () => {
                await audioAPI.sendVoice(session, encodePCM(pcm), false, turn);
            }).catch(error => controller.abort(error)).finally(() => { queued--; });
        }
        node.port.onmessage = ({ data }: MessageEvent<Int16Array>) => {
            if (turn.aborted) return;
            let squares = 0;
            for (const sample of data) squares += (sample / 32768) ** 2;
            const rms = Math.sqrt(squares / data.length);
            const level = Math.min(1, rms * 6);
            const voiced = rms >= .013;
            if (!speaking) {
                preRoll.push(data);
                if (preRoll.length > 4) preRoll.shift();
                consecutive = voiced ? consecutive + 1 : 0;
                publish("listening", level);
                if (++waiting > 250) { controller.abort(Error("timeout")); return; }
                if (consecutive < 2) return;
                speaking = true;
                for (const frame of preRoll) { send(frame); frames++; }
                preRoll.length = 0;
                return;
            }
            publish("recognizing", level, partial);
            send(data);
            frames++;
            silence = voiced ? 0 : silence + 1;
            if (silence < 7 && frames < 340) return;
            releaseCapture();
            publish("recognizing", 0, partial);
            void sending.then(() => audioAPI.sendVoice(session, "", true, turn)).catch(error => controller.abort(error));
        };
        node.addEventListener("processorerror", lost, { once: true });
        source.connect(node);
        publish("listening");
        for (;;) {
            event = await audioAPI.readStream(session, turn);
            turn.throwIfAborted();
            if (event.Type === "partial") {
                partial = (partial + event.Text).slice(0, 4000);
                publish("recognizing", undefined, partial);
            } else if (event.Type === "final") {
                return event.Text;
            } else if (event.Type !== "waiting") {
                throw Error("connection");
            }
        }
    } finally {
        clearTimeout(timeout);
        releaseCapture();
        controller.abort();
        signal.removeEventListener("abort", abort);
        if (id) await audioAPI.closeStream(id).catch(() => {});
    }
}

export async function streamVoice(audio: VoiceAudio, config: Config, text: string, signal: AbortSignal,
    onPlaying: () => void) {
    const id = await audioAPI.startSpeechStream(text);
    const context = audio.context;
    const gain = context.createGain();
    gain.gain.value = config.Volume;
    const chunks = new Set<AudioBufferSourceNode>();
    let element: HTMLAudioElement | undefined;
    let destination: MediaStreamAudioDestinationNode | undefined;
    let end = context.currentTime;
    let playing = false;
    const stop = () => { for (const source of chunks) source.stop(); };
    signal.addEventListener("abort", stop, { once: true });
    try {
        signal.throwIfAborted();
        if (config.Output && typeof HTMLMediaElement.prototype.setSinkId === "function") {
            destination = context.createMediaStreamDestination();
            element = new Audio();
            element.srcObject = destination.stream;
            await outputDevice(element, config.Output);
            await element.play();
            gain.connect(destination);
        } else {
            gain.connect(context.destination);
        }
        for (;;) {
            while (end > context.currentTime + 1.5) await wait(100, signal);
            const event = await audioAPI.readStream(id, signal);
            signal.throwIfAborted();
            if (event.Type === "waiting") continue;
            if (event.Type === "done") break;
            if (event.Type !== "audio") throw Error("speech");
            const raw = atob(event.Audio);
            if (!raw.length) continue;
            const buffer = context.createBuffer(1, raw.length / 2, rate);
            const channel = buffer.getChannelData(0);
            for (let i = 0; i < channel.length; i++) {
                const sample = raw.charCodeAt(2 * i) | (raw.charCodeAt(2 * i + 1) << 8);
                channel[i] = (sample & 32768 ? sample - 65536 : sample) / 32768;
            }
            const source = context.createBufferSource();
            source.buffer = buffer;
            source.playbackRate.value = config.Rate;
            source.connect(gain);
            chunks.add(source);
            source.onended = () => { chunks.delete(source); source.disconnect(); };
            end = Math.max(end, context.currentTime + .025);
            source.start(end);
            end += buffer.duration / config.Rate;
            if (!playing) { playing = true; onPlaying(); }
        }
        while (chunks.size) await wait(80, signal);
    } finally {
        signal.removeEventListener("abort", stop);
        stop();
        gain.disconnect();
        element?.pause();
        if (element) element.srcObject = null;
        if (destination) stopStream(destination.stream);
        await audioAPI.closeStream(id).catch(() => {});
    }
}

function wait(ms: number, signal: AbortSignal) {
    signal.throwIfAborted();
    return new Promise<void>((resolve, reject) => {
        const timer = setTimeout(() => { signal.removeEventListener("abort", abort); resolve(); }, ms);
        function abort() { clearTimeout(timer); reject(signal.reason); }
        signal.addEventListener("abort", abort, { once: true });
    });
}
