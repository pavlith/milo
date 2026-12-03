import { ContributionRegistry } from "../../contributions.ts";
import type { EditorFeedback } from "../../editors/lifecycle.ts";
import { EditorManager } from "../../editors/manager.ts";
import type { EditorWorkspace } from "../../editors/model.ts";
import type { EditorRegistry } from "../../editors/registry.ts";
import { ActionRegistry, type ActionContext } from "../../modules/action/registry.ts";
import { SearchRegistry } from "../../modules/search/registry.ts";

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
    return { actions, searches, contributions, registry, manager };
}

export type WorkbenchRuntime = ReturnType<typeof createWorkbenchRuntime>;
