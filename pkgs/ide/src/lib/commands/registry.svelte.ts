import { resolveShortcut } from '../../runtime/actions/shortcuts';
import { editableControl } from '../../runtime/actions/context';
import { titleOf, type Action } from '../../runtime/actions/registry';
import { showChoices } from '../monaco/quick-access.svelte';
import { Keybindings } from '../../runtime/actions/keybindings.svelte';
import { SvelteSet } from 'svelte/reactivity';
import { constants as ids } from './constants';
import type { Command } from '../extensions/contributions.svelte';
import type { WorkbenchState } from '../workbench/state.svelte';

export interface MenuGroup { id: string; title: string; items: Command[]; }

function flattenMenus(groups: readonly MenuGroup[]): Command[] {
    const visit = (items: readonly Command[]): Command[] => items.flatMap(item => [item, ...visit(item.children ?? [])]);
    return groups.flatMap(group => visit(group.items));
}

export class Commands {
    private disabled = new SvelteSet<string>();
    pick?: (folder: boolean) => void;
    private revision = $state(0);
    private sequence = 0;
    private readonly metadata = new WeakMap<Action, Command>();
    private readonly externalSources = new WeakMap<Command, Action>();
    private readonly registered = new WeakMap<Command, { id: string; owner: string }>();
    private readonly invocations = new Map<string, { item: Command; args: unknown[]; result?: unknown }>();
    constructor(private bench: WorkbenchState) {
        bench.lifetime.add(bench.runtime.actions.subscribe(() => { this.revision++; }));
        bench.lifetime.add(() => this.invocations.clear());
    }
    get contributed() {
        this.revision;
        return new Map(this.bench.runtime.actions.list().flatMap(action => {
            const command = action.owner === 'ide.facade' ? undefined : this.metadata.get(action);
            return command ? [[command.id, command] as const] : [];
        }));
    }
    register(item: Command, owner: string) {
        if (this.contributed.has(item.id)) throw Error('Duplicate contribution: ' + item.id);
        const id = owner + '.command-' + ++this.sequence;
        const release = this.bench.runtime.actions.register({
            id, owner, title: item.title,
            enabled: () => !item.disabled && !this.bench.lifetime.disposed,
            validate: args => Object.keys(args).length === 1 && this.invocations.has(args.call),
            run: async args => {
                const invocation = this.invocations.get(args.call)!;
                this.bench.palette = false;
                this.bench.events.emit('command', item.id);
                invocation.result = await invocation.item.run(this.bench, ...invocation.args);
            },
        });
        this.metadata.set(this.bench.runtime.actions.lookup(id)!, item);
        this.registered.set(item, { id, owner });
        this.revision++;
        return release;
    }
    getConstants() {
        return Object.fromEntries(
            Object.entries(ids).filter(([, id]) => !this.disabled.has(id))
        ) as Partial<typeof ids>;
    }
    getConstant(key: keyof typeof ids) {
        return { id: key, value: ids[key], active: !this.disabled.has(ids[key]) };
    }
    inactiveConstant(key: keyof typeof ids) {
        const id = ids[key];
        if (!id || this.disabled.has(id)) return false;
        this.disabled.add(id);
        return true;
    }
    reset() {
        this.disabled.clear();
    }
    keybindings = new Keybindings(() => this.available);
    get menus() {
        return this.defaults;
    }
    private defaults: MenuGroup[] = $derived.by(() => {
        const b = this.bench;
        const t = (key: string) => b.prefs.t(key);
        const c = (id: string, title: string, run: () => unknown, shortcut?: string): Command => ({
            id,
            title,
            run,
            shortcut,
        });
        const menu = (name: 'File' | 'Edit' | 'View', items: Command[]) => {
            const extras = [...b.extensions.commands.values()].filter(
                (item) => (item.menu ?? 'View') === name
            );
            const builtins = items.filter(
                (item) => !this.disabled.has(item.id) && !b.extensions.commands.has(item.id)
            );
            return { id: name, title: t('menu.' + name.toLowerCase()), items: [...builtins, ...extras] };
        };
        const layout = b.api.layout;
        return [
            menu('File', [
                c(ids.MENU_FILE_OPEN, t('menu.open'), () => this.pick?.(false), 'Ctrl+O'),
                c('openFolder', t('contextmenu.addFolderToSpace'), () => this.pick?.(true)),
                c('QuickOpenFile', t('menu.searchFiles'), () => (b.quickOpen = true), 'Ctrl+P'),
                c(ids.NEW_FILE_COMMAND_ID, t('menu.newFile'), () => b.explorer.create(false), 'Ctrl+N'),
                c(ids.NEW_FOLDER_COMMAND_ID, t('menu.newFolder'), () => b.explorer.create(true)),
                c('save', t('editor.save'), () => b.save(), 'Ctrl+S'),
                c('saveAll', t('sidebar.explore.saveAll'), () => b.saveAll(), 'Ctrl+Shift+S'),
                c(ids.EDITOR_MENU_CLOSE, t('editor.close'), () => b.active && b.requestClose(b.active)),
                c(ids.EDITOR_MENU_CLOSE_ALL, t('editor.closeAll'), () => b.api.editor.closeAll()),
                c('settings.json', t('menu.editSettings'), () => b.openSettings()),
                c(
                    ids.ACTION_QUICK_ACCESS_SETTINGS,
                    t('menu.settings'),
                    () => (b.auxiliary = 'Settings'),
                    'Ctrl+,'
                ),
            ]),
            menu('Edit', [
                c(ids.ACTION_QUICK_UNDO, t('menu.undo'), () => b.editors?.trigger('undo')),
                c(ids.ACTION_QUICK_REDO, t('menu.redo'), () => b.editors?.trigger('redo')),
                c(ids.ACTION_QUICK_SELECT_ALL, t('menu.selectAll'), () =>
                    b.editors?.trigger('editor.action.selectAll')
                ),
                c(ids.ACTION_QUICK_COPY_LINE_UP, t('menu.copyLineUp'), () =>
                    b.editors?.trigger('editor.action.copyLinesUpAction')
                ),
                c(
                    ids.FIND_IN_WORKSPACE_ID,
                    t('sidebar.search.title'),
                    () => (b.view = 'Search'),
                    'Ctrl+Shift+F'
                ),
            ]),
            menu('View', [
                {
                    id: ids.ACTION_SELECT_THEME,
                    title: t('menu.colorTheme'),
                    shortcut: 'Ctrl+K Ctrl+T',
                    run: (_, id) =>
                        typeof id === 'string'
                            ? b.themes.setTheme(id)
                            : showChoices(b, t('menu.colorTheme'), () =>
                                  b.themes.getThemes().map((theme) => ({
                                      id: theme.id,
                                      label: theme.label,
                                      select: () => b.themes.setTheme(theme.id),
                                  }))
                              ),
                    children: b.themes
                        .getThemes()
                        .map(({ id, label }) => c('theme.' + id, label, () => b.themes.setTheme(id))),
                },
                {
                    id: ids.ACTION_SELECT_LOCALE,
                    title: t('menu.displayLanguage'),
                    run: (_, id) =>
                        typeof id === 'string'
                            ? b.prefs.setLocale(id)
                            : showChoices(b, t('menu.displayLanguage'), () =>
                                  b.prefs.languages.map((locale) => ({
                                      id: locale.id,
                                      label: locale.name,
                                      select: () => b.prefs.setLocale(locale.id),
                                  }))
                              ),
                    children: b.prefs.languages.map(({ id, name }) =>
                        c('locale.' + id, name, () => b.prefs.setLocale(id))
                    ),
                },
                c(
                    ids.MENU_QUICK_COMMAND,
                    t('menu.commandPalette'),
                    () => (b.palette = true),
                    'Ctrl+Shift+P'
                ),
                c(
                    ids.MENU_VIEW_MENUBAR,
                    t('menu.showMenuBar'),
                    layout.toggleMenuBarVisibility,
                    'Ctrl+Shift+U'
                ),
                c(ids.EDITOR_MENU_SPILIT, t('editor.actions.splitRight'), () => b.split()),
                c(ids.EXPLORER_TOGGLE_VERTICAL, t('sidebar.explore.toggleVertical'), () =>
                    b.explorer.rotate()
                ),
                c('sidebar', t('menu.showSideBar'), layout.toggleSidebarVisibility, 'Ctrl+B'),
                c(ids.MENU_VIEW_PANEL, t('menu.showPanel'), layout.togglePanelVisibility, 'Ctrl+J'),
                c(
                    ids.PANEL_PROBLEMS,
                    t('panel.problems.title'),
                    () => b.showPanel('Problems'),
                    'Ctrl+Shift+M'
                ),
                c(
                    ids.MENU_VIEW_AUXILIARY,
                    t('menu.showAuxiliaryBar'),
                    () => (b.auxiliary = b.auxiliary ? null : 'Settings')
                ),
                c(ids.MENU_VIEW_STATUSBAR, t('menu.showStatusBar'), layout.toggleStatusBarVisibility),
                c(
                    ids.MENU_VIEW_ACTIVITYBAR,
                    t('menu.showActivityBar'),
                    layout.toggleActivityBarVisibility
                ),
                c(
                    'mode',
                    t(b.prefs.verticalMenu ? 'menu.menuBarHorizontal' : 'menu.menuBarVertical'),
                    () => (b.prefs.verticalMenu = !b.prefs.verticalMenu)
                ),
                c(ids.COLLAPSE_COMMAND_ID, t('sidebar.explore.collapseFolders'), () =>
                    b.explorer.collapseAll()
                ),
                c(
                    'layout.side',
                    t(layout.position === 'left' ? 'layout.sidebarRight' : 'layout.sidebarLeft'),
                    () => layout.setSideBarPosition(layout.position === 'left' ? 'right' : 'left')
                ),
                c('layout.focus', t('layout.focus'), layout.toggleFocusMode),
                c('layout.zen', t('layout.zen'), layout.toggleZenMode),
                c('layout.preset.default', t('layout.preset.default'), () => layout.applyPreset('default')),
                c('layout.preset.editor', t('layout.preset.editor'), () => layout.applyPreset('editor')),
                c('layout.preset.review', t('layout.preset.review'), () => layout.applyPreset('review')),
                c('layout.reset', t('layout.reset'), layout.reset),
            ]),
        ];
    });
    private available: Command[] = $derived.by(() => [
        ...flattenMenus(this.menus),
        ...[...this.bench.extensions.commands.values()].filter(
            (item) => item.menu === false && !this.disabled.has(item.id)
        ),
    ]);
    private externalItems: Command[] = $derived.by(() => {
        this.revision;
        return this.bench.runtime.actions.list().flatMap(action => {
            if (action.owner === 'ide.facade' || this.metadata.has(action) || action.listed === false ||
                this.bench.runtime.actions.status({ id: action.id }, action.owner) !== 'enabled') return [];
            const item: Command = { id: action.id, title: titleOf(action.title, this.bench.translate), run: () => this.runExternal(action) };
            this.externalSources.set(item, action);
            return [item];
        });
    });
    items: Command[] = $derived([...new Map([
        ...this.available.filter(
            (item) => !item.children || item.shortcut || item.id === ids.ACTION_SELECT_LOCALE
        ),
        ...this.externalItems,
    ].map(item => [item.id, item])).values()]);
    get(id: string) {
        return this.available.find((item) => item.id === id);
    }
    async executeCommand(id: string, ...args: unknown[]) {
        const item = this.get(id);
        if (!item) throw Error('Unknown command: ' + id);
        return this.run(item, ...args);
    }
    async run(item: Command, ...args: unknown[]) {
        if (item.disabled || this.bench.lifetime.disposed) return;
        const external = this.externalSources.get(item);
        if (external) return this.runExternal(external);
        const contributed = this.contributed.get(item.id);
        let ref = this.registered.get(contributed ?? item);
        let release: (() => void) | undefined;
        if (!ref) {
            release = this.register(item, 'ide.facade');
            ref = this.registered.get(item)!;
        }
        const call = String(++this.sequence);
        const invocation = { item, args, result: undefined as unknown };
        this.invocations.set(call, invocation);
        try {
            const succeeded = await this.bench.runtime.actions.invoke({ id: ref.id, args: { call } }, ref.owner, { signal: this.bench.lifetime.signal });
            return succeeded ? invocation.result : undefined;
        } finally {
            this.invocations.delete(call);
            release?.();
            if (release) this.registered.delete(item);
        }
    }
    private async runExternal(action: Action) {
        if (this.bench.lifetime.disposed || this.bench.runtime.actions.lookup(action.id) !== action) return;
        const succeeded = await this.bench.runtime.actions.invoke({ id: action.id }, action.owner, { signal: this.bench.lifetime.signal });
        if (succeeded) {
            this.bench.palette = false;
            this.bench.events.emit('command', action.id);
        }
    }
    shortcut(event: KeyboardEvent) {
        const item = this.keybindings.match(event);
        if (item && !item.disabled) {
            event.preventDefault();
            event.stopPropagation();
            void this.run(item);
        } else {
            const actions = this.bench.runtime.actions;
            const id = resolveShortcut(actions, event, actions.context(), /Macintosh|Mac OS/.test(navigator.userAgent), editableControl(event.composedPath()[0] ?? event.target));
            if (id) {
                event.preventDefault();
                event.stopPropagation();
                void actions.invoke({ id }, '', { signal: this.bench.lifetime.signal });
            }
        }
    }
}
