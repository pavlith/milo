import { readonly, writable } from "svelte/store";
import { audioAPI } from "$lib/platform/desktop/audio";
import type { Config, Diagnostics } from "../../../../bindings/github.com/pavlith/milo/services/audio/models";

const current = writable<{ config: Config; diagnostics: Diagnostics }>();
export const audioState = readonly(current);
let revision = 0;

export async function refreshAudio() {
    const request = ++revision;
    const [config, diagnostics] = await Promise.all([audioAPI.preferences(), audioAPI.diagnostics()]);
    if (request === revision) {
        current.update(previous => ({
            config: previous && JSON.stringify(previous.config) === JSON.stringify(config) ? previous.config : config,
            diagnostics,
        }));
    }
}
