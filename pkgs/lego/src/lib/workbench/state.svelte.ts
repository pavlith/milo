import { QuickAccess } from '../monaco/quick-access.svelte';
import { createControllers, type Controllers } from '../controller';
import { IconThemes } from '../icons/themes.svelte';
import { Builtin } from '../core/builtin.svelte';
import { ActivityBar } from './activity.svelte';
import type { Document, Workspace, WorkspaceChange } from '../workspace/documents';
import { WorkspaceFiles } from '../workspace/files.svelte';
import { Group } from '../editor/group.svelte';
import { Dialogs } from './dialogs.svelte';
import { parseSettings } from '../settings/settings';
import { Layout } from './layout.svelte';
import { Notifications } from './notifications.svelte';
import { Themes } from '../settings/themes.svelte';
import { Commands } from '../commands/registry.svelte';
import { Explorer } from '../explorer/state.svelte';
import type { Editors } from '../editor/monaco';
import { Events } from '../core/events';
import { createWorkbenchAPI, type WorkbenchAPI } from '../core/api';
import { Lifetime } from '../core/lifetime';
import { SvelteMap } from 'svelte/reactivity';
import { Contributions, type Problem } from '../extensions/contributions.svelte';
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
    groups = $state([new Group()]);
    current = $state(this.groups[0]);
    get tabs() {
        return this.current.tabs;
    }
    get active() {
        return this.current.active;
    }
    view = $state<string | null>('Explorer');
    auxiliary = $state<string | null>(null);
    panel = $state(false);
    panelTab = $state('Output');
    maximized = $state(false);
    palette = $state(false);
    output = $state<string[]>([]);
    readonly lifetime = new Lifetime((error) => this.output.push(String(error)));
    modelProblems = new SvelteMap<Document, Problem[]>();
    problemSources = new SvelteMap<string, Problem[]>();
    problems = $derived([...this.modelProblems.values(), ...this.problemSources.values()].flat());
    direction = $state<'vertical' | 'horizontal'>('horizontal');
    quickAccess = new QuickAccess();
    quickOpen = $state(false);
    events = new Events((error) => this.output.push(String(error)));

    activity = new ActivityBar(this);
    notifications = new Notifications(this);
    layout = new Layout(this);
    saving = $state(false);
    search = new Search(this.events);
    prefs = new Preferences((previous, next) => this.events.emit('locale', previous, next));
    icons = new IconThemes(this.prefs);
    themes = new Themes(this.prefs, this.events);
    extensions = new Contributions();
    editorEntry = $state.raw<import('svelte').Component<{ bench: WorkbenchState }>>();
    defaultActions = $state.raw<import('../extensions/contributions.svelte').Command[]>([]);
    defaultMenus = $state.raw<import('../extensions/contributions.svelte').Command[]>([]);
    editorOptions = $state.raw<import('monaco-editor').editor.IEditorOptions>({});
    editors?: Editors;
    container?: HTMLElement;
    explorer = new Explorer(this);
    commands = new Commands(this);
    builtin = new Builtin(this);
    private legacyControllers?: Controllers;
    /** @deprecated Use the feature runtime and api directly. */
    get controllers(): Controllers {
        return this.legacyControllers ??= createControllers(this);
    }
    readonly api: WorkbenchAPI;
    /** @deprecated Use api. */
    get molecule() {
        return this.api;
    }
    get query() {
        return this.search.query;
    }
    set query(value: string) {
        this.search.query = value;
    }
    matches = $derived.by(() => this.search.find(this.files));
    target = $state.raw<{ group: Group; line: number; column: number }>();

    constructor(readonly workspace: Workspace) {
        this.prefs.locale = workspace.defaultLocale ?? 'en';
        this.prefs.update(workspace.settings ?? {});
        this.storage = new WorkspaceFiles(workspace);
        this.api = createWorkbenchAPI(this);
        this.lifetime.add(() => this.events.dispose());
        this.lifetime.add(() => this.quickAccess.dispose());
        this.lifetime.add(() => this.dialogs.dispose());
        this.lifetime.add(() => this.extensions.dispose());
        if (this.files.length) this.open(this.files[0]);
    }
    /** Release instance-owned registrations, including those created before mounting. */
    disposeRegistrations() {
        this.lifetime.dispose();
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
        if (this.lifetime.disposed || this.changing || this.saving ||
            search.query !== query || search.replacement !== replacement ||
            JSON.stringify(search.options) !== options) return;
        const files = [...new Set(this.matches.map((match) => match.file))];
        if (!files.length) return;
        this.events.emit('replaceAll', query, replacement);
        search.replace(files);
        for (const file of files)
            if (this.dirty(file) && !this.groups.some((group) => group.tabs.includes(file))) this.open(file);
    }

    addDocument(file: Document) {
        return this.storage.add(file);
    }
    cloneGroup(source = this.current): Group {
        const group = new Group();
        group.tabs = [...source.tabs];
        group.actions = source.actions;
        group.menus = source.menus;
        this.groups.splice(this.groups.indexOf(source) + 1, 0, group);
        if (source.active) this.open(source.active, group);
        return group;
    }
    runEditorAction(item: import('../extensions/contributions.svelte').Command, group = this.current, file?: Document) {
        if (file) this.open(file, group);
        else this.current = group;
        this.events.emit('editorAction', item.id, group);
        return this.commands.run(item, file ?? group.active, group);
    }
    open(file: Document, group = this.current) {
        const isNew = !group.tabs.includes(file);

        this.current = group;
        this.maximized = false;
        group.open(file);
        if (isNew) this.events.emit('open', file, group);
        this.events.emit('select', file, group);
    }
    jump(file: Document, line: number, column = 1) {
        this.open(file);
        this.target = { group: this.current, line, column };
    }
    split(file = this.active) {
        if (!file) return;
        const group = new Group();
        this.groups.splice(this.groups.indexOf(this.current) + 1, 0, group);
        this.open(file, group);
    }
    moveTab(file: Document, source: Group | undefined, dest: Group, index: number) {
        if (!this.groups.includes(dest)) return;
        const old = dest.tabs.indexOf(file);
        if (old >= 0) dest.tabs.splice(old, 1);
        dest.tabs.splice(index, 0, file);
        this.open(file, dest);
        if (source && source !== dest && source.tabs.includes(file)) {
            source.remove(file);
            if (!source.tabs.length) this.groups.splice(this.groups.indexOf(source), 1);
        }
        this.events.emit('move', file, source ?? dest, dest, index);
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
        if (!group.tabs.includes(file)) return false;
        const active = this.active;
        group.remove(file);
        this.events.emit('close', file, group);
        if (!group.tabs.length && this.groups.length > 1) {
            this.groups.splice(this.groups.indexOf(group), 1);
            if (this.current === group) this.current = this.groups[0];
        }
        if (this.active && this.active !== active) this.events.emit('select', this.active, this.current);
        return true;
    }
    async requestClose(file: Document, group = this.current): Promise<boolean> {
        if (!group.tabs.includes(file)) return true;
        if (this.close(file, group)) return true;
        if (
            this.saving ||
            this.changing ||
            !(await this.dialogs.confirm('Discard changes to ' + file.path + '?'))
        )
            return false;
        if (!group.tabs.includes(file)) return true;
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
            this.output.push('Saved ' + snapshot.path);
            this.events.emit('save', snapshot);
        } catch (error) {
            this.notify('Save failed: ' + String(error));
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
            this.notify('A workspace operation is in progress. Try again when it finishes.');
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
        this.explorer.remap(path, to);
        for (const file of removed) {
            for (const group of [...this.groups]) this.detach(file, group);
        }
        const update = (items: Problem[]) =>
            items.flatMap((item) => {
                if (item.file === this.settingsFile) return [item];
                const next = remap(item.path);
                return next === undefined ? [] : [{ ...item, path: next }];
            });
        for (const file of removed) this.modelProblems.delete(file);
        for (const [file, items] of this.modelProblems) {
            if (items.some((item) => item.path !== file.path))
                this.modelProblems.set(
                    file,
                    items.map((item) => ({ ...item, path: file.path }))
                );
        }
        for (const [id, items] of [...this.problemSources]) this.problemSources.set(id, update(items));
        if (kind === 'delete') this.events.emit('remove', path);
        else {
            this.events.emit('rename', path, to!);
            const renamed = this.files.find((file) => file.path === to);
            if (renamed) this.events.emit('fileName', renamed);
        }
        return true;
    }
}
