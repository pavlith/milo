import type { editor } from 'monaco-editor';
import { loadMonaco } from '../editor/monaco.svelte';
import type { WorkbenchState } from '../workbench/state.svelte';
import type { Document } from '../workspace/documents';

export function createMonacoService(bench: WorkbenchState) {
    return {
        get container() {
            return bench.container ?? null;
        },
        async create(
            target: HTMLElement,
            options?: editor.IStandaloneEditorConstructionOptions,
            overrides?: editor.IEditorOverrideServices
        ) {
            const monaco = await loadMonaco();
            if (bench.lifetime.disposed) throw new DOMException("Disposed", "AbortError");
            return monaco.editor.create(target, options, overrides);
        },
        getEditor: (group = bench.current) => bench.editors?.instances.get(group),
        getModel: (file: Document) => bench.editors?.model(file),
        commandService: bench.commands,
        quickAccess: bench.quickAccess,
    };
}
export type IMonacoService = ReturnType<typeof createMonacoService>;
