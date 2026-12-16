import { CanSpeak, CanTranscribe, Speak, Transcribe } from "../../../../bindings/github.com/pavlith/milo/services/audio/workbench";

export const audioAPI = {
    canTranscribe: () => CanTranscribe(),
    canSpeak: () => CanSpeak(),
    transcribe: (encoded: string, contentType: string, signal: AbortSignal) =>
        Transcribe(encoded, contentType).cancelOn(signal),
    speak: (text: string, signal: AbortSignal) => Speak(text).cancelOn(signal),
};
