import * as Native from "../../../../bindings/github.com/pavlith/milo/services/audio/workbench";

export const audioAPI = {
    startVoice: Native.StartVoice,
    startSpeechStream: Native.StartSpeechStream,
    closeStream: Native.CloseStream,
    readStream: (id: string, signal: AbortSignal) => Native.ReadStream(id).cancelOn(signal),
    sendVoice: (id: string, encoded: string, commit: boolean, signal: AbortSignal) =>
        Native.SendVoice(id, encoded, commit).cancelOn(signal),
    preferences: Native.Preferences,
    savePreferences: Native.SavePreferences,
    providers: Native.Providers,
    diagnostics: Native.Diagnostics,
    storeCredential: Native.StoreCredential,
    probe: Native.Probe,
    transcribe: (encoded: string, contentType: string, signal: AbortSignal) =>
        Native.Transcribe(encoded, contentType).cancelOn(signal),
    speak: (text: string, signal: AbortSignal) => Native.Speak(text).cancelOn(signal),
};
