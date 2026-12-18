import { MonacoThemePolicy } from './theme-policy';
import * as monaco from 'monaco-editor';
import EditorWorker from 'monaco-editor/esm/vs/editor/editor.worker?worker';
import JsonWorker from 'monaco-editor/esm/vs/language/json/json.worker?worker';
import CssWorker from 'monaco-editor/esm/vs/language/css/css.worker?worker';
import HtmlWorker from 'monaco-editor/esm/vs/language/html/html.worker?worker';
import TsWorker from 'monaco-editor/esm/vs/language/typescript/ts.worker?worker';
import type { Document } from '../workspace/documents';
import type { Group } from './group.svelte';
import type { WorkbenchState } from '../workbench/state.svelte';

if (typeof self !== 'undefined')
    self.MonacoEnvironment ??= {
        getWorker(_, language) {
            switch (language) {
                case 'typescript':
                case 'javascript':
                    return new TsWorker();
                case 'json':
                    return new JsonWorker();
                case 'css':
                case 'scss':
                case 'less':
                    return new CssWorker();
                case 'html':
                case 'handlebars':
                    return new HtmlWorker();
                default:
                    return new EditorWorker();
            }
        },
    };

export const monacoThemePolicy = new MonacoThemePolicy((name, data) => {
    monaco.editor.defineTheme(name, data);
    monaco.editor.setTheme(name);
});

let sequence = 0;
export class Editors {
    private root = '/workspace-' + ++sequence + '/';
    private models = new Map<Document, monaco.editor.ITextModel>();
    private byUri = new Map<string, Document>();
    readonly viewStates = new WeakMap<Group, WeakMap<Document, monaco.editor.ICodeEditorViewState | null>>();
    instances = new Map<Group, monaco.editor.IStandaloneCodeEditor>();
    constructor(readonly bench: WorkbenchState) {}
    private path(file: Document) {
        return file === this.bench.settingsFile
            ? this.root + 'preferences/settings.json'
            : this.root + 'files/' + file.path;
    }
    model(file: Document) {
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
        if (!this.models.has(file)) return;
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
    listen() {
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
        for (const file of this.models.keys()) this.release(file);
    }
}
export { monaco };
