import { AudioLines } from "@lucide/svelte";
import type { ContributionRegistry } from "@milo-platform/workbench/contributions";

export const audioSettingsPageID = "milo.audio.settings";
const sections = ["general", "input", "output", "stt", "tts", "conversation"] as const;

export function registerAudio(registry: ContributionRegistry, open: () => void) {
    return registry.activate("milo.audio", add => {
        add("settingsPage", {
            id: audioSettingsPageID, title: "audio.title", pluginName: "audio.title",
            sections: sections.map(id => ({ id, title: "audio.section." + id })),
        }, { icon: AudioLines, load: () => import("./settings.svelte") });
        add("action", { id: audioSettingsPageID, title: "audio.title" }, { icon: AudioLines, run: open });
    });
}
