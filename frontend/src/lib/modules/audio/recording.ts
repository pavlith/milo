import { openMicrophone, stopStream } from "./devices.ts";

export const maxRecordingBytes = 8 * 1024 * 1024;
export const maxRecordingMS = 60_000;
export const maxDraftLength = 4000;

const formats = ["audio/webm;codecs=opus", "audio/webm", "audio/mp4", "audio/ogg;codecs=opus", "audio/ogg", "audio/wav"];

export function microphoneAvailable(): boolean {
    return typeof MediaRecorder !== "undefined" &&
        typeof navigator !== "undefined" && !!navigator.mediaDevices?.getUserMedia &&
        typeof MediaRecorder.isTypeSupported === "function" &&
        formats.some(format => MediaRecorder.isTypeSupported(format));
}

export function appendTranscript(draft: string, transcript: string): string {
    const text = transcript.trim();
    if (!text) throw new Error("empty");
    const result = draft + (draft && !/\s$/.test(draft) ? " " : "") + text;
    if (result.length > maxDraftLength) throw new Error("draftLimit");
    return result;
}

export async function encodeRecording(blob: Blob, signal: AbortSignal): Promise<string> {
    signal.throwIfAborted();
    if (!blob.size || blob.size > maxRecordingBytes) throw new Error("recordingLimit");
    const bytes = new Uint8Array(await blob.arrayBuffer());
    signal.throwIfAborted();
    let binary = "";
    for (let offset = 0; offset < bytes.length; offset += 16384) {
        binary += String.fromCharCode(...bytes.subarray(offset, offset + 16384));
    }
    return btoa(binary);
}

type Capture = {
    open: (signal: AbortSignal) => Promise<MediaStream>;
    recorder: (stream: MediaStream) => MediaRecorder;
};

const browserCapture: Capture = {
    open: openMicrophone,
    recorder: (stream) => {
        const mimeType = formats.find(format => MediaRecorder.isTypeSupported(format));
        if (!mimeType) throw new Error("unsupported");
        return new MediaRecorder(stream, { mimeType, audioBitsPerSecond: 64_000 });
    },
};

// A recording is returned only after an explicit finish request. Cancellation,
// unexpected device loss and size/time limits discard data without uploading it.
export async function recordMicrophone(signal: AbortSignal, finish: AbortSignal, onRecording: () => void,
    capture: Capture = browserCapture): Promise<Blob> {
    signal.throwIfAborted();
    const stream = await capture.open(signal);
    try {
        signal.throwIfAborted();
        const recorder = capture.recorder(stream);
        const chunks: Blob[] = [];
        let size = 0;
        return await new Promise<Blob>((resolve, reject) => {
            let settled = false;
            let finishing = false;
            let timer: ReturnType<typeof setTimeout>;
            let stopTimer: ReturnType<typeof setTimeout>;
            const tracks = stream.getTracks();

            function cleanup() {
                clearTimeout(timer);
                clearTimeout(stopTimer);
                signal.removeEventListener("abort", cancel);
                finish.removeEventListener("abort", stop);
                recorder.removeEventListener("dataavailable", data);
                recorder.removeEventListener("stop", stopped);
                recorder.removeEventListener("error", failed);
                for (const track of tracks) track.removeEventListener("ended", failed);
                if (recorder.state !== "inactive") {
                    try { recorder.stop(); } catch { /* device already closed */ }
                }
            }

            function fail(error: unknown) {
                if (settled) return;
                settled = true;
                cleanup();
                reject(error);
            }
            function cancel() { fail(signal.reason); }
            function failed() { fail(new Error("captureFailed")); }
            function data(event: BlobEvent) {
                if (settled || !event.data.size) return;
                size += event.data.size;
                if (size > maxRecordingBytes) { fail(new Error("recordingLimit")); return; }
                chunks.push(event.data);
            }
            function stopped() {
                if (settled) return;
                if (!finishing || !size) { failed(); return; }
                const blob = new Blob(chunks, { type: recorder.mimeType || chunks[0]?.type });
                settled = true;
                cleanup();
                resolve(blob);
            }
            function stop() {
                if (settled || finishing) return;
                if (recorder.state !== "recording") { failed(); return; }
                finishing = true;
                clearTimeout(timer);
                stopTimer = setTimeout(failed, 5000);
                try { recorder.stop(); } catch { failed(); }
            }

            recorder.addEventListener("dataavailable", data);
            recorder.addEventListener("stop", stopped);
            recorder.addEventListener("error", failed);
            for (const track of tracks) track.addEventListener("ended", failed);
            signal.addEventListener("abort", cancel, { once: true });
            finish.addEventListener("abort", stop, { once: true });
            if (signal.aborted || finish.aborted) { fail(new Error("cancelled")); return; }
            try {
                recorder.start(250);
                timer = setTimeout(() => fail(new Error("recordingLimit")), maxRecordingMS);
                onRecording();
            } catch (error) { fail(error); }
        });
    } finally {
        stopStream(stream);
    }
}

export function recordingCapture(config: NonNullable<Parameters<typeof openMicrophone>[1]>): Capture {
    return { ...browserCapture, open: signal => openMicrophone(signal, config) };
}
