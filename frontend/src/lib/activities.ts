import { writable } from "svelte/store";
import type { EditorMetadata } from "./editors/model.ts";
import type { Reference } from "./modules/action/registry.ts";

export interface Activity extends EditorMetadata {
    id: string;
    owner: string;
    order?: number;
    placement?: "footer";
    action?: Reference;
}

export function activityRegistry() {
    const entries = new Map<string, Activity>();
    const { subscribe, set } = writable<readonly Activity[]>([]);
    const publish = () => set([...entries.values()].sort((a, b) => (a.order ?? 0) - (b.order ?? 0)));

    return {
        subscribe,
        register(definition: Activity) {
            const { id, owner } = definition;
            if (!owner || !id.startsWith(owner + ".") || entries.has(id)) {
                throw new Error(`Invalid or duplicate activity ID ${id}`);
            }
            const activity = Object.freeze({ ...definition });
            entries.set(id, activity);
            publish();
            return () => {
                if (entries.get(id) !== activity) return;
                entries.delete(id);
                publish();
            };
        },
    };
}
