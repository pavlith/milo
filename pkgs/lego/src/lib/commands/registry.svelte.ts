import { showChoices } from '../monaco/quick-access.svelte';
import { Menus, type MenuGroup } from './menu.svelte';
import { Keybindings } from './keybindings.svelte';
import { SvelteSet } from 'svelte/reactivity';
import { constants as ids } from './constants';
import type { Command } from '../extensions/contributions.svelte';
import type { WorkbenchState } from '../workbench/state.svelte';

export class Commands {
    private disabled = new SvelteSet<string>();
    pick?: (folder: boolean) => void;
    constructor(private bench: WorkbenchState) {}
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
    menu = new Menus(() => this.defaults);
    keybindings = new Keybindings(() => this.available);
    get menus() {
        return this.menu.groups;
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
        const layout = b.molecule.layout;
        return [
            menu('File', [
                c(ids.MENU_FILE_OPEN, t('menu.open'), () => this.pick?.(false), 'Ctrl+O'),
                c('openFolder', t('contextmenu.addFolderToSpace'), () => this.pick?.(true)),
                c('QuickOpenFile', 'Search files by name', () => (b.quickOpen = true), 'Ctrl+P'),
                c(ids.NEW_FILE_COMMAND_ID, t('menu.newFile'), () => b.explorer.create(false), 'Ctrl+N'),
                c(ids.NEW_FOLDER_COMMAND_ID, t('menu.newFolder'), () => b.explorer.create(true)),
                c('save', 'Save', () => b.save(), 'Ctrl+S'),
                c('saveAll', t('sidebar.explore.saveAll'), () => b.saveAll(), 'Ctrl+Shift+S'),
                c(ids.EDITOR_MENU_CLOSE, t('editor.close'), () => b.active && b.requestClose(b.active)),
                c(ids.EDITOR_MENU_CLOSE_ALL, t('editor.closeAll'), () => b.molecule.editor.closeAll()),
                c('settings.json', 'Edit settings.json', () => b.openSettings()),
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
                    'Move sidebar to ' + (layout.position === 'left' ? 'right' : 'left'),
                    () => layout.setSideBarPosition(layout.position === 'left' ? 'right' : 'left')
                ),
                c('layout.reset', 'Reset layout', layout.reset),
            ]),
        ];
    });
    private available: Command[] = $derived([
        ...this.menu.all,
        ...[...this.bench.extensions.commands.values()].filter(
            (item) => item.menu === false && !this.disabled.has(item.id)
        ),
    ]);
    items: Command[] = $derived(
        this.menu.all.filter(
            (item) => !item.children || item.shortcut || item.id === ids.ACTION_SELECT_LOCALE
        )
    );
    get(id: string) {
        return this.available.find((item) => item.id === id);
    }
    async executeCommand(id: string, ...args: unknown[]) {
        const item = this.get(id);
        if (!item) throw Error('Unknown command: ' + id);
        return this.run(item, ...args);
    }
    async run(item: Command, ...args: unknown[]) {
        if (item.disabled) return;
        this.bench.palette = false;
        this.bench.events.emit('command', item.id);
        try {
            return await item.run(this.bench, ...args);
        } catch (error) {
            this.bench.notify(String(error));
        }
    }
    shortcut(event: KeyboardEvent) {
        const item = this.keybindings.match(event);
        if (item && !item.disabled) {
            event.preventDefault();
            event.stopPropagation();
            void this.run(item);
        }
    }
}
