import { get } from 'svelte/store';
import type { ViewDescriptor, Panel, StatusItem } from '../../runtime/contributions';
import Files from '@lucide/svelte/icons/files';
import SearchIcon from '@lucide/svelte/icons/search';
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

export const contributionKey = (id: string) => 'x' + Array.from(new TextEncoder().encode(id), byte => byte.toString(16).padStart(2, '0')).join('');
export class Contributions {
    private revision = $state(0);
    private readonly viewAliases = new WeakMap<object, string>();
    private readonly viewMetadata = new WeakMap<Component, View>();
    private readonly editorMetadata = new WeakMap<object, EditorView>();
    constructor(private readonly bench: WorkbenchState) {
        const registry = bench.runtime.contributions;
        for (const source of [registry.views, registry.panels, registry.statusItems])
            bench.lifetime.add(source.subscribe(() => { this.revision++; }));
        bench.lifetime.add(registry.editors.subscribe(() => { this.revision++; }));
    }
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
    get commands() { return this.bench.commands.contributed; }
    get views(): ReadonlyMap<string, View> {
        this.revision;
        const registry = this.bench.runtime.contributions;
        return new Map([...get(registry.views), ...get(registry.panels), ...get(registry.statusItems)].flatMap(entry => {
            const component = 'component' in entry && entry.component;
            const view = component && this.viewMetadata.get(component as Component);
            return view ? [[view.id, view] as const] : [];
        }));
    }
    /** Legacy IDs are presentation aliases only; runtime entries own providers and lifetime. */
    viewID(entry: ViewDescriptor | Panel | StatusItem) {
        const provider = 'component' in entry ? entry.component : 'load' in entry ? entry.load : undefined;
        return (
            (provider &&
                (this.viewAliases.get(provider) ?? this.viewMetadata.get(provider as Component)?.id)) ||
            entry.id
        );
    }
    get runtimeViews() {
        this.revision;
        return get(this.bench.runtime.contributions.views);
    }
    initializeFileViews() {
        const scope = new Lifetime((error) => this.bench.notify(String(error)));
        this.bench.lifetime.add(() => scope.dispose());
        const register = (
            alias: string,
            title: string,
            source: () => Promise<{ default: Component<{ bench: WorkbenchState }> }>,
            icon?: import('../../runtime/actions/registry').ActionIcon,
            enabled?: () => boolean
        ) => {
            const id = 'ide.file.' + contributionKey(alias);
            const load = async () => {
                const { default: Content } = await source();
                return {
                    default: ((internals) => Content(internals, { bench: this.bench })) as Component,
                };
            };
            this.viewAliases.set(load, alias);
            const registry = this.bench.runtime.contributions;
            const release =
                alias === 'Settings'
                    ? registry.register(
                          'ide.file',
                          'view',
                          { id, title, kind: 'custom', region: 'secondary' },
                          { load }
                      )
                    : registry.register(
                          'ide.file',
                          'view',
                          { id, title, kind: 'custom', region: 'primary', activity: id },
                          { load, when: enabled }
                      );
            scope.add(() => {
                void release();
            });
            if (alias !== 'Settings') {
                const release = registry.register('ide.file', 'activity', { id, title }, { icon });
                scope.add(() => {
                    void release();
                });
            }
        };
        register(
            'Explorer',
            'sidebar.explore.title',
            () => import('../explorer/Explorer.svelte'),
            Files,
            () => this.bench.builtin.enabled('builtInExplorerActivityItem')
        );
        register(
            'Search',
            'sidebar.search.title',
            () => import('../search/Search.svelte'),
            SearchIcon,
            () => this.bench.builtin.enabled('builtInSearchActivityItem')
        );
        register('Settings', 'menu.settings', () => import('../settings/Settings.svelte'));
    }

    private registerView(owner: string, view: View, scope: Lifetime) {
        const registry = this.bench.runtime.contributions;
        const id = owner + '.' + contributionKey(view.id);
        const component: Component = (internals) => view.component(internals, { bench: this.bench });
        this.viewMetadata.set(component, view);
        const metadata = { id, title: view.title, order: view.order };
        const release =
            view.area === 'panel'
                ? registry.register(owner, 'panel', metadata, { component })
                : view.area === 'status'
                  ? registry.register(
                        owner,
                        'statusItem',
                        { ...metadata, align: view.align === 'right' ? 'end' : 'start' },
                        { component }
                    )
                  : view.area === 'auxiliary'
                    ? registry.register(
                          owner,
                          'view',
                          { ...metadata, kind: 'custom', region: 'secondary' },
                          { component }
                      )
                    : registry.register(
                          owner,
                          'view',
                          { ...metadata, kind: 'custom', region: 'primary', activity: id },
                          { component }
                      );
        scope.add(() => {
            void release();
        });
        if (view.area === 'sidebar') {
            const releaseActivity = registry.register(owner, 'activity', metadata, {});
            scope.add(() => {
                void releaseActivity();
            });
        }
    }
    updateView(view: View) {
        const registry = this.bench.runtime.contributions;
        const entries =
            view.area === 'panel'
                ? get(registry.panels)
                : view.area === 'status'
                  ? get(registry.statusItems)
                  : get(registry.views);
        const entry = entries.find((entry) => this.viewID(entry) === view.id);
        if (!entry || !this.views.has(view.id) || this.views.get(view.id)?.area !== view.area)
            return false;
        const previous = 'component' in entry && entry.component as Component | undefined;
        const component: Component = previous && this.viewMetadata.get(previous)?.component === view.component
            ? previous
            : (internals) => view.component(internals, { bench: this.bench });
        this.viewMetadata.set(component, view);
        const metadata = { id: entry.id, title: view.title, order: view.order };
        if (view.area === 'panel') return registry.update(entry.owner, 'panel', metadata, { component });
        if (view.area === 'status')
            return registry.update(
                entry.owner,
                'statusItem',
                { ...metadata, align: view.align === 'right' ? 'end' : 'start' },
                { component }
            );
        if (!('kind' in entry) || entry.kind !== 'custom') return false;
        const { owner } = entry;
        const updated =
            entry.region === 'primary'
                ? registry.update(
                      owner,
                      'view',
                      {
                          ...metadata,
                          kind: 'custom',
                          region: 'primary',
                          activity: entry.activity,
                          movable: entry.movable,
                      },
                      { component, when: entry.when }
                  )
                : registry.update(
                      owner,
                      'view',
                      { ...metadata, kind: 'custom', region: 'secondary' },
                      { component, when: entry.when }
                  );
        if (view.area === 'sidebar')
            registry.update(owner, 'activity', metadata, {
                icon: get(registry.activities).find((item) => item.id === entry.id)?.icon,
            });
        return updated;
    }
    get editors() {
        this.revision;
        return new Map(this.bench.runtime.registry.list().flatMap(entry => {
            const view = this.editorMetadata.get(entry);
            return view ? [[view.id, view] as const] : [];
        }));
    }
    editorType(file: Document) {
        this.revision;
        return this.bench.runtime.registry.list().find(entry => this.editorMetadata.get(entry)?.accepts(file))?.id ?? 'ide.text';
    }
    editorView(type: string) {
        const entry = this.bench.runtime.registry.get(type);
        return entry && this.editorMetadata.get(entry);
    }
    private disposers = new Map<string, () => void>();

    load(ext: Extension, bench: WorkbenchState) {
        if (bench.lifetime.disposed) throw Error('Workbench has been disposed');
        if (this.disposers.has(ext.id)) throw Error('Duplicate extension: ' + ext.id);
        if (ext.disable || [...this.filters].some((filter) => filter(ext))) return;
        this.pending.delete(ext.id);
        const owner = 'ide.extension.' + contributionKey(ext.id);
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
                scope.add(bench.commands.register(command, owner));
            for (const view of ext.views ?? []) {
                if (
                    ['Explorer', 'Search', 'Settings', 'Problems', 'Output', 'Notifications'].includes(
                        view.id
                    )
                )
                    throw Error('Reserved view: ' + view.id);
                if (this.views.has(view.id)) throw Error('Duplicate contribution: ' + view.id);
                this.registerView(owner, view, scope);
                scope.add(() => {
                    if (bench.view === view.id) bench.view = 'Explorer';
                    if (bench.auxiliary === view.id) bench.auxiliary = null;
                    if (bench.panelTab === view.id) bench.panelTab = 'Output';
                });
            }
            for (const editor of ext.editors ?? []) {
                if (this.editors.has(editor.id)) throw Error('Duplicate contribution: ' + editor.id);
                const id = owner + '.' + contributionKey(editor.id);
                const release = bench.runtime.contributions.register(owner, 'editor', { id, kind: 'resource', title: editor.id }, {
                    load: () => import('../editor/ResourceEditor.svelte'),
                    describe: resource => {
                        const file = bench.editorState.document(resource);
                        return file && editor.accepts(file) ? { title: file.path } : undefined;
                    },
                    canRestore: resource => {
                        const file = bench.editorState.document(resource);
                        return !!file && editor.accepts(file);
                    },
                    createSession: () => ({ state: bench.editorState, dispose() {} }),
                });
                this.editorMetadata.set(bench.runtime.registry.get(id)!, editor);
                this.revision++;
                scope.add(() => { void release(); });
            }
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
