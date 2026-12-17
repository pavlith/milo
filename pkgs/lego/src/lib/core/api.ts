import { createMonacoService } from '../monaco/service';
import type { WorkbenchState } from '../workbench/state.svelte';
import { createProblems } from '../workbench/problems';
import { createSettings } from '../settings/settings';
import { createEditorServices } from '../editor/editor-api';
import { createFolderTree } from '../explorer/folder-api';
import { createExtensionServices } from '../extensions/extension-api';
import { createViewServices } from '../workbench/view-api';
import { createLocaleService } from '../settings/locale-api';

export function createWorkbenchAPI(bench: WorkbenchState) {
    const { resolve, ...editorServices } = createEditorServices(bench);
    return {
        signal: bench.lifetime.signal,
        onDispose: (cleanup: () => void) => bench.lifetime.add(cleanup),
        ...editorServices,
        ...createExtensionServices(bench),
        ...createViewServices(bench),
        monacoService: createMonacoService(bench),
        /** @deprecated Use feature runtimes directly. */
        get controllers() { return bench.controllers; },
        event: bench.events,
        builtin: bench.builtin,
        keybinding: bench.commands.keybindings,
        layout: bench.layout,
        explorer: bench.explorer,
        folderTree: createFolderTree(bench, resolve),
        notification: bench.notifications,
        problems: createProblems(bench),
        search: bench.search,
        dialogs: bench.dialogs,
        settings: createSettings(bench),
        colorTheme: bench.themes,
        iconTheme: bench.icons,
        i18n: createLocaleService(bench),
    };
}
export type WorkbenchAPI = ReturnType<typeof createWorkbenchAPI>;

/** @deprecated Use createWorkbenchAPI. */
export const createServices = createWorkbenchAPI;
/** @deprecated Use WorkbenchAPI. */
export type Molecule = WorkbenchAPI;
