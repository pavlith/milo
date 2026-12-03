import type { SystemServices } from "$lib/platform/system";
import type { MobileLifecycle } from "$lib/platform/types";
import { SvelteSet } from "svelte/reactivity";
import type { Setting, Snapshot } from "../../../../bindings/github.com/pavlith/milo/services/settings/models";
import { projectService } from "../backend-store";
import { runGuarded } from "../operation-guard";
import type { ProjectionState } from "../projection";
import { applySettings } from "./entries";

export { editorStatusID, themeID, toastsID } from "./ids";

export function createSettingsState(service: SystemServices["settings"], presentation?: MobileLifecycle) {
    const settings = projectService(service, applySettings, undefined, 0, presentation);
    type Mutation = (api: Awaited<ReturnType<typeof service.connect>>) => PromiseLike<void>;
    const pending = new SvelteSet<string>();
    const categoryKey = (category: string) => "category:" + category;

    function settingPending({ id, category }: Setting["schema"]) {
        return pending.has(id) || pending.has(categoryKey(category));
    }

    return {
        settings,
        settingPending,
        updateSetting(schema: Setting["schema"], mutate: Mutation) {
            if (settingPending(schema)) return;
            return runGuarded(pending, [schema.id], async () => mutate(await service.connect()));
        },
        resetSettingsCategory(category: string, entries: readonly Setting[]) {
            const keys = [categoryKey(category), ...entries.map(({ schema }) => schema.id)];
            return runGuarded(pending, keys, async () => (await service.connect()).ResetCategory(category));
        },
    };
}

export function preference(state: SettingsState, id: string): Setting | undefined {
    return state.status === "ready" ? state.value.entries?.find(({ schema }) => schema.id === id) : undefined;
}

export type SettingsState = ProjectionState<Snapshot>;
