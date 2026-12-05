import { writable } from "svelte/store";
import type { Translate } from "../runtime/actions/registry.ts";
import type { Provider, Result, SearchGroup } from "../runtime/search/registry.ts";
import type { WorkbenchRuntime } from "../runtime/shared/runtime.ts";

const mobileLabels: Record<string, string> = {
    "workbench.search.editors": "mobile.resources",
    "workbench.search.openTab": "mobile.resource.opened",
    "workbench.search.openEditor": "mobile.resource.open",
};

export const mobileSearchTranslation =
    (t: Translate): Translate =>
    (key, ...args) =>
        t((typeof key === "string" ? mobileLabels[key] : undefined) ?? key, ...args);

export function createMobileSearch(runtime: WorkbenchRuntime) {
    const query = writable("");
    const groups = writable<readonly SearchGroup[]>([]);
    const session = runtime.createSearchSession(groups.set);
    function cancel() {
        session.cancel();
        groups.set([]);
    }
    return {
        query,
        groups,
        run(input: string, providers: readonly Provider[]) {
            if (input.trim()) session.query(input, providers);
            else cancel();
            return cancel;
        },
        invoke(result: Result) {
            if (result.action) {
                return runtime.actions.invoke(result.action, result.owner, { signal: runtime.lifetime.signal });
            }
        },
    };
}
