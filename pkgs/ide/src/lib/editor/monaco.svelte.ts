import { MonacoThemePolicy } from './theme-policy';
import type * as monaco from 'monaco-editor';
import type { Document } from '../workspace/documents';
import type { Group } from './group.svelte';
import type { WorkbenchState } from '../workbench/state.svelte';

let loaded: typeof monaco | undefined;
let loading: Promise<typeof monaco> | undefined;
export const monacoThemePolicy = new MonacoThemePolicy((name, data) => {
    loaded?.editor.defineTheme(name, data);
    loaded?.editor.setTheme(name);
});
export function loadMonaco() {
    return loading ??= import('./monaco-engine').then(module => {
        loaded = module.monaco;
        monacoThemePolicy.refresh();
        return loaded;
    }).catch(error => { loading = undefined; throw error; });
}

let sequence = 0;
export class Editors {
    private root = '/workspace-' + ++sequence + '/';
    private models = new Map<Document, monaco.editor.ITextModel>();
    private byUri = new Map<string, Document>();
    instances = new Map<Group, monaco.editor.IStandaloneCodeEditor>();
    private engine = $state.raw<typeof monaco>();
    private disposed = false;
    constructor(readonly bench: WorkbenchState) {}
    async ready() {
        const engine = await loadMonaco();
        if (this.disposed || this.bench.lifetime.disposed) throw new DOMException('Disposed', 'AbortError');
        this.engine = engine;
        return engine;
    }
    private path(file: Document) {
        return file === this.bench.settingsFile
            ? this.root + 'preferences/settings.json'
            : this.root + 'files/' + file.path;
    }
    model(file: Document) {
        const monaco = this.engine;
        if (!monaco) throw Error("Call Editors.ready before creating a model");
        let model = this.models.get(file);
        if (model && model.uri.path !== this.path(file)) {
            this.release(file);
            model = undefined;
        }
        if (!model) {
            const uri = monaco.Uri.from({ scheme: 'file', path: this.path(file) });
            model = monaco.editor.createModel(file.value, file.language, uri);
            model.onDidChangeContent(() => {
                const value = model!.getValue();
                if (file.value === value) return;
                file.value = value;
                this.bench.events.emit('update', file);
            });
            this.models.set(file, model);
            this.byUri.set(model.uri.toString(), file);
            this.updateMarkers(file, model.uri);
        }
        return model;
    }
    release(file: Document) {
        const model = this.models.get(file);
        if (!model) return;
        this.models.delete(file);
        this.byUri.delete(model.uri.toString());
        this.bench.diagnostics.removeModel(file);
        model.dispose();
    }
    sync(file: Document) {
        // Observe host replacements without allocating models for unopened resources.
        void file.value; void file.language; void file.path;
        const monaco = this.engine;
        if (!monaco || !this.models.has(file)) return;
        const model = this.model(file);
        if (file.language && model.getLanguageId() !== file.language)
            monaco.editor.setModelLanguage(model, file.language);
        if (model.getValue() !== file.value) {
            model.pushStackElement();
            model.pushEditOperations(
                [],
                [{ range: model.getFullModelRange(), text: file.value }],
                () => null
            );
            model.pushStackElement();
        }
    }
    private updateMarkers(file: Document, resource: monaco.Uri) {
        const monaco = this.engine!;
        const markers = monaco.editor.getModelMarkers({ resource });
        if (!markers.length) {
            this.bench.diagnostics.removeModel(file);
            return;
        }
        this.bench.diagnostics.setModel(
            file,
            markers.map((marker) => ({
                path: file.path,
                file,
                line: marker.startLineNumber,
                column: marker.startColumn,
                message: marker.message,
                severity:
                    marker.severity === monaco.MarkerSeverity.Error
                        ? 'error'
                        : marker.severity === monaco.MarkerSeverity.Warning
                          ? 'warning'
                          : 'info',
            }))
        );
    }
    async listen() {
        const monaco = await this.ready();
        return monaco.editor.onDidChangeMarkers((resources) => {
            for (const resource of resources) {
                const file = this.byUri.get(resource.toString());
                if (file) this.updateMarkers(file, resource);
            }
        });
    }
    trigger(action: string) {
        const editor = this.instances.get(this.bench.current);
        editor?.focus();
        editor?.trigger('menu', action, null);
    }
    dispose() {
        this.disposed = true;
        for (const file of this.models.keys()) this.release(file);
    }
}

