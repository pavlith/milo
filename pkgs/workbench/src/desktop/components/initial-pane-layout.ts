import type { PreferenceStorage } from "@milo-platform/workbench/model/platform";
import type { Pane } from "paneforge";
import { tick } from "svelte";

// Keep the configured expanded size as PaneForge's starting geometry, and
// collapse panels on first use once that size can be remembered.
export function collapseInitially(
    storage: Pick<PreferenceStorage, "getItem">,
    group: string,
    pane: () => ReturnType<typeof Pane> | undefined,
    onReady?: () => void
) {
    let initialized = false;
    return () => {
        if (initialized) return;
        initialized = true;
        try {
            if (storage.getItem(`paneforge:${group}`) !== null) {
                onReady?.();
                return;
            }
        } catch {
            // Use the default layout if storage is unavailable.
        }
        void tick().then(() => {
            pane()?.collapse();
            onReady?.();
        });
    };
}
