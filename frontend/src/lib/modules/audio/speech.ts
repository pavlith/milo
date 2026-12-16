const maxSpeechBytes = 4 * 1024 * 1024;
const maxTextBytes = 16000;

export type SpeechState =
    | { phase: "idle" }
    | { phase: "loading" | "error"; index: number }
    | { phase: "ready"; index: number; url: string };

export function spokenText(parts: readonly { text: string; target?: unknown }[]): string {
    // Verified citations are displayed as links, not spoken. Unverified citation
    // markers must not expose internal resource addresses to the audio provider.
    return parts.filter(part => !part.target).map(part => part.text).join("")
        .replace(/\[\[(?:source|fragment):[^\]\n]*\]\]/g, "")
        .trim();
}

export function speechBlob(encoded: string, contentType = "audio/mpeg"): Blob {
    if (!encoded || encoded.length > Math.ceil(maxSpeechBytes / 3) * 4) throw Error("invalid speech");
    const binary = atob(encoded);
    if (!binary.length || binary.length > maxSpeechBytes) throw Error("invalid speech");
    const bytes = Uint8Array.from(binary, char => char.charCodeAt(0));
    if (contentType !== "audio/mpeg" && contentType !== "audio/wav") throw Error("invalid speech format");
    return new Blob([bytes], { type: contentType });
}

type ObjectURLs = Pick<typeof URL, "createObjectURL" | "revokeObjectURL">;

// Only the currently requested message owns an audio URL. Late results after
// cancellation or chat switching cannot replace playback or retain a blob.
export function createSpeechSession(
    synthesize: (text: string, signal: AbortSignal) => Promise<{ Data: string; ContentType: string }>,
    publish: (state: SpeechState) => void,
    urls: ObjectURLs = URL,
) {
    let run: AbortController | undefined;
    let url: string | undefined;
    function stop() {
        const previous = run;
        run = undefined;
        previous?.abort();
        if (url) urls.revokeObjectURL(url);
        url = undefined;
        publish({ phase: "idle" });
    }
    async function start(index: number, text: string) {
        stop();
        if (!text.trim() || new TextEncoder().encode(text).length > maxTextBytes) {
            publish({ phase: "error", index });
            return;
        }
        const current = new AbortController();
        run = current;
        publish({ phase: "loading", index });
        try {
            const encoded = await synthesize(text, current.signal);
            if (run !== current || current.signal.aborted) return;
            url = urls.createObjectURL(speechBlob(encoded.Data, encoded.ContentType));
            publish({ phase: "ready", index, url });
        } catch {
            if (run === current && !current.signal.aborted) {
                run = undefined;
                publish({ phase: "error", index });
            }
        }
    }
    return { start, stop };
}
