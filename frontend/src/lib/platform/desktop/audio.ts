import * as Native from "../../../../bindings/github.com/pavlith/milo/services/audio/workbench";

export const audioAPI = {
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
