import { AudioLines } from "@lucide/svelte";
import type { ContributionRegistry, SettingsField } from "@pavlith/ide/runtime/contributions";

export const audioSettingsPageID = "milo.audio.settings";
const field = (id: string, title = "field." + id, options?: string[]): SettingsField =>
    ({ id, title: "audio." + title, options: options?.map(key => "audio." + key) });
const provider = (id: string, ...choices: string[]) =>
    field(id, "providerLabel", ["none", ...choices].map(key => "provider." + key));
const groups = {
    general: [field("Enabled", "enabled"), field("Endpoint"), field("credentials", "credentials", ["provider.openai", "provider.compatible"]),
        field("key", "key", ["storeKey", "removeKey", "probe"])],
    input: [field("Input", "microphone", ["systemDevice", "testMic"]), field("EchoCancellation"), field("NoiseSuppression"), field("AutoGainControl")],
    output: [field("Output", "speaker", ["systemDevice", "testOutput"]), field("Volume", "volume"), field("Rate", "rate")],
    stt: [provider("STT", "whisper", "openai", "compatible"), field("STTModel"), field("Language")],
    tts: [provider("TTS", "espeak", "openai", "compatible"), field("TTSModel"), field("Voice")],
    conversation: [provider("Realtime", "openai", "offline"), field("RealtimeModel"), field("AutoSpeak", "autoSpeak")],
};

export function registerAudio(registry: ContributionRegistry, open: () => void) {
    return registry.activate("milo.audio", add => {
        add("settingsPage", {
            id: audioSettingsPageID, category: "core", order: 20, title: "audio.title", pluginName: "audio.title",
            sections: Object.entries(groups).map(([id, fields]) => ({ id, fields, title: "audio.section." + id })),
        }, { icon: AudioLines, load: () => import("./settings.svelte") });
        add("action", { id: audioSettingsPageID, title: "audio.title" }, { icon: AudioLines, run: open });
    });
}
