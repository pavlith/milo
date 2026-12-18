import type { editor } from 'monaco-editor';
import type { Document } from '../workspace/documents';
import type { Group } from '../editor/group.svelte';

export interface WorkbenchEvents {
    problem: [problem: import('../extensions/contributions.svelte').Problem];
    searchChange: [value: string, replacement: string];
    editorAction: [id: string, group: Group];
    closeOther: [file: Document, group: Group];
    closeLeft: [file: Document, group: Group];
    closeRight: [file: Document, group: Group];
    closeSaved: [group: Group];
    contextMenu: [id: string, path: string];
    rightClick: [path: string];
    loadData: [path: string];
    fileName: [file: Document];
    auxiliary: [id: string | null];
    status: [id: string];
    panelClose: [id: string];
    panelTool: [id: string];
    theme: [theme: import('../settings/themes.svelte').ColorTheme];
    search: [
        query: string,
        replacement: string,
        options: import('../search/state.svelte').SearchOptions,
    ];
    replaceAll: [query: string, replacement: string];
    resultClick: [match: import('../search/state.svelte').Match];
    explorerAction: [id: string];
    panelAction: [panel: string, id: string];
    collapse: [];
    removePanel: [id: string];
    drop: [from: string, to: string];
    expand: [paths: string[]];
    selectFile: [file: Document];
    layout: [direction: 'vertical' | 'horizontal'];
    create: [path: string, folder: boolean];
    rename: [path: string, to: string];
    remove: [path: string];
    move: [file: Document, from: Group, to: Group, index: number];
    update: [file: Document];
    saveAll: [group?: Group];
    closeAll: [group: Group];
    ready: [container: HTMLElement];
    open: [file: Document, group: Group];
    select: [file: Document, group: Group];
    close: [file: Document, group: Group];
    save: [file: Document];
    mount: [instance: editor.IStandaloneCodeEditor, group: Group];
    locale: [previous: string, next: string];
    panel: [id: string];
    activity: [id: string];
    view: [id: string | null];
    settings: [settings: import('../settings/preferences.svelte').Settings];
    command: [id: string];
    notify: [message: string];
}

export class Events {
    private listeners = new Map<keyof WorkbenchEvents, Set<(...args: unknown[]) => void>>();
    private disposed = false;
    private report: (error: unknown) => void;
    constructor(report: (error: unknown) => void) { this.report = report; }
    listen =
        <K extends keyof WorkbenchEvents>(event: K) =>
        (listener: (...args: WorkbenchEvents[K]) => void) =>
            this.on(event, listener);
    on<K extends keyof WorkbenchEvents>(name: K, handler: (...args: WorkbenchEvents[K]) => void) {
        if (this.disposed) return () => {};
        let listeners = this.listeners.get(name);
        if (!listeners) this.listeners.set(name, (listeners = new Set()));
        const listener = (...args: unknown[]) => handler(...(args as WorkbenchEvents[K]));
        listeners.add(listener);
        return () => {
            listeners.delete(listener);
            if (!listeners.size && this.listeners.get(name) === listeners) this.listeners.delete(name);
        };
    }
    emit<K extends keyof WorkbenchEvents>(name: K, ...args: WorkbenchEvents[K]) {
        if (this.disposed) return;
        for (const handler of [...(this.listeners.get(name) ?? [])]) {
            if (this.disposed) break;
            try {
                handler(...args);
            } catch (error) {
                this.report(error);
            }
        }
    }
    dispose() {
        this.disposed = true;
        this.clear();
    }
    clear() {
        this.listeners.clear();
    }
}
