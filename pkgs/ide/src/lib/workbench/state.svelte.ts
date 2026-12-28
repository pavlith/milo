import { createMemoryStorage, type PreferenceStorage } from '../../runtime/model/platform';
import { createWorkbenchRuntime } from '../../runtime/shared/runtime';
import { actionLayer, focusFlags } from '../../runtime/actions/context';
import type { DisplayText } from '../../runtime/model/text';
import type { ActionContext, ContextFlag } from '../../runtime/actions/registry';
import { QuickAccess } from '../monaco/quick-access.svelte';
import { IconThemes } from '../icons/themes.svelte';
import { Builtin } from '../core/builtin.svelte';
import { ActivityBar } from './activity.svelte';
import type { Document, Workspace, WorkspaceChange } from '../workspace/documents';
import { WorkspaceFiles } from '../workspace/files.svelte';
import type { Group } from '../editor/group.svelte';
import { EditorState, type EditorTarget } from '../editor/state.svelte';
import { DiagnosticsState } from './diagnostics.svelte';
import { Dialogs } from './dialogs.svelte';
import { parseSettings } from '../settings/settings';
import { Layout } from './layout.svelte';
import { Notifications } from './notifications.svelte';
import { AppearanceRuntime } from '../settings/appearance.svelte';
import { Commands } from '../commands/registry.svelte';
import { Explorer } from '../explorer/state.svelte';
import type { Editors } from '../editor/monaco.svelte';
import { Events } from '../core/events';
import { createWorkbenchAPI, type WorkbenchAPI } from '../core/api';
import { Lifetime } from '../core/lifetime';
import { Contributions } from '../extensions/contributions.svelte';
import { Preferences } from '../settings/preferences.svelte';
import { Search } from '../search/state.svelte';

export class WorkbenchState {
    dialogs = new Dialogs();
    settingsFile = $state<Document>({ path: 'settings.json', language: 'json', value: '' });
    private savedSettings = $state('');
    private readonly storage: WorkspaceFiles;
    get files() {
        return this.storage.files;
    }
    get folders() {
        return this.storage.folders;
    }
    get directories() {
        return this.storage.directories;
    }
    get changing() {
        return this.storage.changing;
    }
    documents = $derived([...this.files, this.settingsFile]);
    get groups() {
        return this.editorState.groups;
    }
    get current() {
        return this.editorState.current;
    }
    set current(group: Group) {
        this.editorState.focus(group);
    }
    get tabs() {
        return this.current.tabs;
    }
    get active() {
        return this.current.active;
    }
    readonly layout = new Layout(this);
    get view(): string | null {
        return this.layout.primaryView;
    }
    set view(value: string | null) {
        this.layout.primaryView = value;
    }
    get auxiliary(): string | null {
        return this.layout.secondaryView;
    }
    set auxiliary(value: string | null) {
        this.layout.secondaryView = value;
    }
    get panel(): boolean {
        return this.layout.panelVisible;
    }
    set panel(value: boolean) {
        this.layout.panelVisible = value;
    }
    panelTab = $state('Output');
    get maximized() {
        return this.layout.panelMaximized;
    }
    set maximized(value: boolean) {
        this.layout.panelMaximized = value;
    }
    palette = $state(false);
    output = $state<string[]>([]);
    readonly lifetime = new Lifetime((error) => this.output.push(String(error)));
    readonly diagnostics = new DiagnosticsState();
    get modelProblems() {
        return this.diagnostics.models;
    }
    get problemSources() {
        return this.diagnostics.sources;
    }
    get problems() {
        return this.diagnostics.items;
    }
    private preferredDirection = $state<'vertical' | 'horizontal'>('horizontal');
    get direction(): 'vertical' | 'horizontal' {
        const root = this.editorState.state.layout?.root;
        return root?.kind === 'split' ? root.direction : this.preferredDirection;
    }
    set direction(value: 'vertical' | 'horizontal') {
        this.preferredDirection = value;
        this.runtime.manager.setLayoutDirection(value);
    }
    quickAccess = new QuickAccess();
    quickOpen = $state(false);
    events = new Events((error) => this.output.push(String(error)));
    readonly editorState = new EditorState(
        this.events,
        () => {
            this.maximized = false;
        },
        createWorkbenchRuntime({
            context: () => this.actionContext(),
            report: (failure) => this.output.push(String(failure)),
        })
    );
    readonly runtime = this.editorState.runtime;

    activity = new ActivityBar(this);
    notifications = new Notifications(this);
    saving = $state(false);
    search = new Search(this.events);
    prefs = new Preferences((previous, next) => this.events.emit('locale', previous, next));
    icons = new IconThemes(this.prefs);
    readonly appearance: AppearanceRuntime;
    get themes() {
        return this.appearance.themes;
    }
    get userThemes() {
        return this.appearance.userThemes;
    }
    extensions = new Contributions(this);
    editorEntry = $state.raw<import('svelte').Component<{ bench: WorkbenchState }>>();
    defaultActions = $state.raw<import('../extensions/contributions.svelte').Command[]>([]);
    defaultMenus = $state.raw<import('../extensions/contributions.svelte').Command[]>([]);
    editorOptions = $state.raw<import('monaco-editor').editor.IEditorOptions>({});
    editors?: Editors;
    container?: HTMLElement;
    explorer = new Explorer(this);
    commands = new Commands(this);
    builtin = new Builtin(this);
    readonly api: WorkbenchAPI;
    get query() {
        return this.search.query;
    }
    set query(value: string) {
        this.search.query = value;
    }
    matches = $derived.by(() => this.search.find(this.files));
    get target() {
        return this.editorState.target;
    }
    set target(value: EditorTarget | undefined) {
        this.editorState.target = value;
    }

    readonly preferences: PreferenceStorage;
    constructor(readonly workspace: Workspace) {
        this.preferences = workspace.preferences ?? createMemoryStorage();
        this.prefs.locale = workspace.defaultLocale ?? 'en';
        this.prefs.update(workspace.settings ?? {});
        this.storage = new WorkspaceFiles(workspace);
        this.appearance = new AppearanceRuntime({
            prefs: this.prefs,
            events: this.events,
            themeStorage: workspace.themeStorage,
        });
        this.editorState.editorType = (file) => this.extensions.editorType(file);
        this.editorState.editorView = (type) => this.extensions.editorView(type);
        this.editorState.resourceOf = (file) =>
            file === this.settingsFile ? 'settings:' : 'file:' + file.path;
        this.editorState.resolveDocument = (ref) =>
            ref === 'settings:'
                ? this.settingsFile
                : this.files.find((file) => 'file:' + file.path === ref);
        this.editorState.getEditors = () => this.editors;
        this.lifetime.add(() => this.runtime.lifetime.dispose());
        this.extensions.initializeFileViews();
        this.activity.initialize();
        this.api = createWorkbenchAPI(this);
        this.lifetime.add(() => this.events.dispose());
        this.lifetime.add(() => this.diagnostics.clear());
        this.lifetime.add(() => this.quickAccess.dispose());
        this.lifetime.add(() => this.dialogs.dispose());
        this.lifetime.add(() => this.appearance.dispose());
        this.lifetime.add(() => this.extensions.dispose());
        if (this.files.length) this.open(this.files[0]);
        this.layout.initialize(workspace.layoutStorage);
        this.lifetime.add(() => this.layout.dispose());
    }
    /** Release instance-owned registrations, including those created before mounting. */
    disposeRegistrations() {
        return this.lifetime.dispose();
    }

    translate = (text: DisplayText, ...args: (string | number)[]) => {
        const value =
            typeof text === 'string'
                ? this.prefs.t(text)
                : ((this.prefs.locale === 'ru' ? text.ru : undefined) ?? text.en);
        return value.replace(/\{(\d+)\}/g, (match, index) =>
            args[Number(index)] === undefined ? match : String(args[Number(index)])
        );
    };

    private actionContext(): ActionContext {
        const layer = actionLayer(
            !!this.dialogs.current,
            this.palette || this.quickOpen,
            this.quickOpen ? '' : '>'
        );
        const flags: ContextFlag[] = [layer, 'group'];
        if (this.runtime.manager.focusedGroup.activeId) flags.push('editor');
        if (this.runtime.manager.state.groups.length > 1) flags.push('multiple-groups');
        if (typeof document !== 'undefined') flags.push(...focusFlags(document.activeElement));
        return { layer, flags };
    }

    selectSearchMatch(match: import('../search/state.svelte').Match) {
        this.events.emit('resultClick', match);
        this.jump(match.file, match.line, match.column);
    }
    async replaceAllMatches() {
        const search = this.search;
        if (!this.matches.length || this.changing || this.saving || this.lifetime.disposed) return;
        const query = search.query;
        const replacement = search.replacement;
        const options = JSON.stringify(search.options);
        if (!(await this.dialogs.confirm(this.prefs.t('search.replaceAll') + '?'))) return;
        if (
            this.lifetime.disposed ||
            this.changing ||
            this.saving ||
            search.query !== query ||
            search.replacement !== replacement ||
            JSON.stringify(search.options) !== options
        )
            return;
        const files = [...new Set(this.matches.map((match) => match.file))];
        if (!files.length) return;
        this.events.emit('replaceAll', query, replacement);
        search.replace(files);
        for (const file of files)
            if (this.dirty(file) && !this.groups.some((group) => group.tabs.includes(file)))
                this.open(file);
    }

    addDocument(file: Document) {
        return this.storage.add(file);
    }
    cloneGroup(source = this.current): Group {
        return this.editorState.clone(source);
    }
    runEditorAction(
        item: import('../extensions/contributions.svelte').Command,
        group = this.current,
        file?: Document
    ) {
        if (!this.groups.includes(group)) return;
        if (file) this.open(file, group);
        else this.current = group;
        this.events.emit('editorAction', item.id, group);
        return this.commands.run(item, file ?? group.active, group);
    }
    open(file: Document, group = this.current) {
        this.editorState.open(file, group);
    }
    jump(file: Document, line: number, column = 1) {
        this.editorState.jump(file, line, column);
    }
    split(file = this.active) {
        this.editorState.split(file);
    }
    moveTab(file: Document, source: Group | undefined, dest: Group, index: number) {
        this.editorState.move(file, source, dest, index);
    }
    refreshSettings() {
        if (this.dirty(this.settingsFile)) return;
        this.savedSettings = JSON.stringify(this.prefs.getSettings(), null, 4);
        this.settingsFile.value = this.savedSettings;
    }
    openSettings() {
        this.refreshSettings();
        this.open(this.settingsFile);
    }
    dirty(file: Document) {
        if (file === this.settingsFile) return this.savedSettings !== file.value;
        return this.storage.dirty(file);
    }
    close(file: Document, group = this.current) {
        if (
            this.dirty(file) &&
            !this.groups.some((other) => other !== group && other.tabs.includes(file))
        )
            return false;
        return this.detach(file, group);
    }
    private detach(file: Document, group: Group) {
        return this.editorState.detach(file, group);
    }
    async requestClose(file: Document, group = this.current): Promise<boolean> {
        if (!group.tabs.includes(file)) return true;
        if (this.close(file, group)) return true;
        if (
            this.saving ||
            this.changing ||
            !(await this.dialogs.confirm(this.prefs.t('workspace.discard').replace('{0}', file.path)))
        )
            return false;
        if (!group.tabs.includes(file)) return true;
        if (this.lifetime.disposed || this.saving || this.changing) return false;
        // A second view may have opened while the confirmation was pending.
        if (this.close(file, group)) return true;
        file.value = file === this.settingsFile ? this.savedSettings : this.storage.original(file);
        return this.close(file, group);
    }
    async save(file = this.active) {
        if (!file || this.saving || this.changing || !this.dirty(file)) return;
        const snapshot = { ...file };
        this.saving = true;
        try {
            if (file === this.settingsFile) {
                this.prefs.update(parseSettings(snapshot.value, this));
                this.savedSettings = snapshot.value;
            } else {
                if (!(await this.storage.save(snapshot))) return;
            }
            this.output.push(this.prefs.t('workspace.saved').replace('{0}', snapshot.path));
            this.events.emit('save', snapshot);
        } catch (error) {
            this.notify(this.prefs.t('workspace.saveFailed').replace('{0}', String(error)));
            this.showPanel('Output');
        } finally {
            this.saving = false;
        }
    }
    async saveAll(group?: Group) {
        for (const file of [...(group?.tabs ?? this.documents)]) await this.save(file);
        this.events.emit('saveAll', group);
    }
    notify(message: string) {
        this.output.push(message);
        this.notifications.add(message);
    }
    showPanel(tab: string) {
        if (tab === 'Notifications') this.notifications.markRead();
        if (this.panelTab !== tab || !this.panel) this.events.emit('panel', tab);
        this.panelTab = tab;
        this.panel = true;
    }
    toggleView(view: string) {
        this.view = this.view === view ? null : view;
        this.events.emit('activity', view);
    }

    async change(kind: WorkspaceChange['kind'], path: string, folder = false, to?: string, value = '') {
        if (this.saving || this.changing) {
            this.notify(this.prefs.t('workspace.busy'));
            return false;
        }
        let result;
        try {
            const pending = this.storage.change({
                kind,
                path,
                folder,
                to,
                value: kind === 'create' && !folder ? value : undefined,
            });
            result = pending instanceof Promise ? await pending : pending;
        } catch (error) {
            this.notify(String(error));
            return false;
        }
        if (!result) return false;
        const { created, removed, remap } = result;
        if (kind === 'create') {
            if (created) this.open(created);
            this.events.emit('create', path, folder);
            return true;
        }
        for (const file of this.files) this.editorState.resource(file);
        this.explorer.remap(path, to);
        for (const file of removed) {
            for (const group of [...this.groups]) this.detach(file, group);
        }
        this.diagnostics.remap(removed, remap, this.settingsFile);
        if (kind === 'delete') this.events.emit('remove', path);
        else {
            this.events.emit('rename', path, to!);
            const renamed = this.files.find((file) => file.path === to);
            if (renamed) this.events.emit('fileName', renamed);
        }
        return true;
    }
}
