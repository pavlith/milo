import { ContributionRegistry } from "../../contributions.ts";
import type { EditorFeedback } from "../../editors/lifecycle.ts";
import { EditorManager } from "../../editors/manager.ts";
import type { EditorWorkspace } from "../../editors/model.ts";
import type { EditorRegistry } from "../../editors/registry.ts";
import { ActionRegistry, type ActionContext } from "../../modules/action/registry.ts";
import { SearchRegistry, type SearchGroup } from "../../modules/search/registry.ts";
import { createWorkbenchLifetime } from "./lifetime.ts";

export interface WorkbenchRuntimeOptions {
    context: () => ActionContext;
    report: ConstructorParameters<typeof ActionRegistry>[1];
    // Register the shell's known editor types before restoring its workspace.
    registerEditors?: (contributions: ContributionRegistry) => void;
    loadWorkspace?: (registry: EditorRegistry) => EditorWorkspace;
    editorFeedback?: EditorFeedback;
}

// One independent registry graph per mounted shell. Native connections,
// workspace storage, UI context and contribution activation belong to the shell.
export function createWorkbenchRuntime(options: WorkbenchRuntimeOptions) {
    const actions = new ActionRegistry(options.context, options.report);
    const searches = new SearchRegistry();
    const contributions = new ContributionRegistry(actions, searches);
    const registry = contributions.editors;
    options.registerEditors?.(contributions);
    const manager = new EditorManager(registry, options.loadWorkspace?.(registry), options.editorFeedback);
    contributions.bindEditorManager(manager);
    const lifetime = createWorkbenchLifetime();
    // These run after shell listeners/connections have been stopped.
    lifetime.add(() => contributions.releaseOnUnmount());
    lifetime.add(() => manager.releaseOnUnmount());
    function createSearchSession(publish: (groups: readonly SearchGroup[]) => void) {
        const session = searches.session((groups) => {
            if (!lifetime.signal.aborted) publish(groups);
        });
        lifetime.add(session.cancel);
        return {
            query: (...args: Parameters<typeof session.query>) => {
                if (!lifetime.signal.aborted) session.query(...args);
            },
            cancel: session.cancel,
        };
    }
    return { actions, searches, contributions, registry, manager, lifetime, createSearchSession };
}

export type WorkbenchRuntime = ReturnType<typeof createWorkbenchRuntime>;
