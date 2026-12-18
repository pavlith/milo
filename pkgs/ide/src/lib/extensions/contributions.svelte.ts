import { normalizeLocale, type ILocale } from '../i18n/locale';
import type { Component } from 'svelte';
import { SvelteMap } from 'svelte/reactivity';
import { Lifetime } from '../core/lifetime';
import type { Document } from '../workspace/documents';
import type { Group } from '../editor/group.svelte';
import type { WorkbenchState } from '../workbench/state.svelte';

export interface Command {
    id: string;
    title: string;
    shortcut?: string;
    menu?: 'File' | 'Edit' | 'View' | false;
    children?: Command[];
    disabled?: boolean;
    run: (bench: WorkbenchState, ...args: unknown[]) => unknown;
}
export interface View {
    id: string;
    title: string;
    order?: number;
    align?: 'left' | 'right';
    area: 'sidebar' | 'auxiliary' | 'panel' | 'status';
    component: Component<{ bench: WorkbenchState }>;
}
export interface EditorView {
    id: string;
    accepts: (file: Document) => boolean;
    component: Component<{ bench: WorkbenchState; group: Group; file: Document }>;
}
export interface ExtensionLifetime {
    readonly signal: AbortSignal;
    onDispose(cleanup: () => void): () => void;
}
export interface Extension {
    id: string;
    name?: string;
    displayName?: string;
    description?: string;
    version?: string;
    publisher?: string;
    disable?: boolean;
    icon?: string | Component;
    categories?: string[];
    extensionKind?: string[];
    commands?: Command[];
    contributes?: {
        languages?: ILocale[];
        commands?: Command[];
        iconThemes?: import('../icons/themes.svelte').IconTheme[];
        themes?: import('../settings/themes.svelte').ColorTheme[];
    };
    dispose?: () => void;
    views?: View[];
    editors?: EditorView[];
    activate?: (bench: WorkbenchState, lifetime: ExtensionLifetime) => void | (() => void);
}
export interface Problem {
    file?: Document;
    path: string;
    line: number;
    column?: number;
    severity: 'error' | 'warning' | 'info';
    message: string;
}

export class Contributions {
    initialized = $state(false);
    loaded = new SvelteMap<string, Extension>();
    private pending = new SvelteMap<string, Extension>();
    private filters = new Set<(extension: Extension) => boolean>();
    inactive(filter: (extension: Extension) => boolean) {
        this.filters.add(filter);
        return () => this.filters.delete(filter);
    }
    getExtension(id: string) {
        return this.loaded.get(id) ?? this.pending.get(id);
    }
    getAllExtensions() {
        return [...this.loaded.values(), ...this.pending.values()];
    }
    add(items: Extension[]) {
        const added: Extension[] = [];
        for (const item of items) {
            if (
                item.disable ||
                this.getExtension(item.id) ||
                [...this.filters].some((filter) => filter(item))
            )
                continue;
            this.pending.set(item.id, item);
            added.push(item);
        }
        return added;
    }
    activate(items: Extension[], bench: WorkbenchState) {
        for (const item of items) {
            if (this.loaded.has(item.id)) continue;
            this.load(this.pending.get(item.id) ?? item, bench);
        }
    }
    commands = new SvelteMap<string, Command>();
    views = new SvelteMap<string, View>();
    editors = new SvelteMap<string, EditorView>();
    private disposers = new Map<string, () => void>();

    load(ext: Extension, bench: WorkbenchState) {
        if (bench.lifetime.disposed) throw Error('Workbench has been disposed');
        if (this.disposers.has(ext.id)) throw Error('Duplicate extension: ' + ext.id);
        if (ext.disable || [...this.filters].some((filter) => filter(ext))) return;
        this.pending.delete(ext.id);
        const scope = new Lifetime((error) => bench.notify(String(error)));
        const register = <T extends { id: string }>(target: Map<string, T>, item: T) => {
            if (target.has(item.id)) throw Error('Duplicate contribution: ' + item.id);
            target.set(item.id, item);
            scope.add(() => {
                if (target.get(item.id) === item) target.delete(item.id);
            });
        };
        const dispose = () => {
            this.disposers.delete(ext.id);
            this.loaded.delete(ext.id);
            scope.dispose();
        };
        this.disposers.set(ext.id, dispose);
        this.loaded.set(ext.id, ext);
        try {
            for (const locale of ext.contributes?.languages ?? []) {
                if (bench.prefs.packs.get(locale.id) === locale) continue;
                register(bench.prefs.packs, normalizeLocale(locale));
                scope.add(() => {
                    if (bench.prefs.locale === locale.id) bench.prefs.locale = 'en';
                });
            }
            for (const theme of ext.contributes?.themes ?? []) {
                if (bench.themes.isRegistered(theme)) continue;
                scope.add(bench.themes.registerTheme(theme));
                scope.add(() => {
                    if (bench.prefs.theme === theme.id) bench.prefs.theme = 'vs-dark';
                    if (bench.prefs.editorTheme === theme.id) bench.prefs.editorTheme = '';
                });
            }
            for (const theme of ext.contributes?.iconThemes ?? []) {
                if (bench.icons.registry.get(theme.id) === theme) continue;
                register(bench.icons.registry, theme);
                scope.add(() => {
                    if (bench.icons.current === theme.id) bench.icons.setTheme('vs-minimal');
                });
            }
            for (const command of [...(ext.commands ?? []), ...(ext.contributes?.commands ?? [])])
                register(this.commands, command);
            for (const view of ext.views ?? []) {
                if (
                    ['Explorer', 'Search', 'Settings', 'Problems', 'Output', 'Notifications'].includes(
                        view.id
                    )
                )
                    throw Error('Reserved view: ' + view.id);
                register(this.views, view);
                scope.add(() => {
                    if (bench.view === view.id) bench.view = 'Explorer';
                    if (bench.auxiliary === view.id) bench.auxiliary = null;
                    if (bench.panelTab === view.id) bench.panelTab = 'Output';
                });
            }
            for (const editor of ext.editors ?? []) register(this.editors, editor);
            if (ext.dispose) scope.add(() => ext.dispose?.());
            const stop = ext.activate?.(bench, {
                signal: scope.signal,
                onDispose: (cleanup) => scope.add(cleanup),
            });
            if (stop) scope.add(stop);
        } catch (error) {
            dispose();
            throw error;
        }
    }
    unload(id: string) {
        this.pending.delete(id);
        this.disposers.get(id)?.();
    }
    dispose() {
        for (const stop of [...this.disposers.values()].reverse()) stop();
        this.initialized = false;
        this.pending.clear();
        this.filters.clear();
    }
    area(area: View['area']) {
        return [...this.views.values()]
            .filter((view) => view.area === area)
            .sort((a, b) => (a.order ?? 0) - (b.order ?? 0));
    }
}
