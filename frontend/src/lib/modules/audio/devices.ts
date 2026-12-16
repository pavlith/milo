type InputPreferences = {
    Input: string;
    EchoCancellation: boolean;
    NoiseSuppression: boolean;
    AutoGainControl: boolean;
};

export function mediaDevices() {
    return typeof navigator === "undefined" ? undefined : navigator.mediaDevices;
}

export function audioSupport() {
    const devices = mediaDevices();
    const constraints = devices?.getSupportedConstraints?.();
    return {
        capture: typeof devices?.getUserMedia === "function",
        enumerate: typeof devices?.enumerateDevices === "function",
        input: constraints?.deviceId === true,
        output: typeof HTMLMediaElement !== "undefined" && typeof HTMLMediaElement.prototype.setSinkId === "function",
        level: typeof AudioContext !== "undefined",
        EchoCancellation: constraints?.echoCancellation === true,
        NoiseSuppression: constraints?.noiseSuppression === true,
        AutoGainControl: constraints?.autoGainControl === true,
    };
}

export async function listAudioDevices() {
    const devices = await mediaDevices()?.enumerateDevices() ?? [];
    return {
        inputs: devices.filter(device => device.kind === "audioinput"),
        outputs: devices.filter(device => device.kind === "audiooutput"),
    };
}

export async function microphonePermission(): Promise<PermissionState | "unknown"> {
    try {
        return (await navigator.permissions.query({ name: "microphone" as PermissionName })).state;
    } catch { return "unknown"; }
}

export function stopStream(stream: MediaStream) {
    if (activeInput === stream) activeInput = undefined;
    for (const track of stream.getTracks()) track.stop();
}

let opening = false;
let activeInput: MediaStream | undefined;
export async function openMicrophone(signal: AbortSignal, config?: InputPreferences) {
    signal.throwIfAborted();
    const devices = mediaDevices();
    if (!devices?.getUserMedia) throw Error("unsupported");
    if (opening || activeInput) throw Error("microphoneBusy");
    const support = audioSupport();
    const audio: MediaTrackConstraints = {};
    if (config) {
        if (support.input && config.Input) audio.deviceId = { exact: config.Input };
        if (support.EchoCancellation) audio.echoCancellation = config.EchoCancellation;
        if (support.NoiseSuppression) audio.noiseSuppression = config.NoiseSuppression;
        if (support.AutoGainControl) audio.autoGainControl = config.AutoGainControl;
    }
    opening = true;
    try {
        let stream: MediaStream;
        try {
            stream = await devices.getUserMedia({ audio, video: false });
        } catch (error) {
            signal.throwIfAborted();
            if (!audio.deviceId || !(error instanceof DOMException) || !["OverconstrainedError", "NotFoundError"].includes(error.name)) throw error;
            delete audio.deviceId;
            stream = await devices.getUserMedia({ audio, video: false });
        }
        if (signal.aborted) {
            stopStream(stream);
            signal.throwIfAborted();
        }
        activeInput = stream;
        return stream;
    } finally { opening = false; }
}

export function monitorLevel(context: AudioContext, stream: MediaStream, publish: (level: number) => void) {
    const source = context.createMediaStreamSource(stream);
    const analyser = context.createAnalyser();
    analyser.fftSize = 512;
    source.connect(analyser);
    const samples = new Float32Array(analyser.fftSize);
    const timer = setInterval(() => {
        analyser.getFloatTimeDomainData(samples);
        const rms = Math.sqrt(samples.reduce((sum, value) => sum + value * value, 0) / samples.length);
        publish(Math.min(1, rms * 4));
    }, 60);
    return () => { clearInterval(timer); source.disconnect(); analyser.disconnect(); publish(0); };
}

export async function outputDevice(element: HTMLMediaElement, id: string) {
    if (!id || !element.setSinkId) return;
    try { await element.setSinkId(id); }
    catch (error) {
        if (!(error instanceof DOMException) || error.name !== "NotFoundError") throw error;
        await element.setSinkId("");
    }
}
