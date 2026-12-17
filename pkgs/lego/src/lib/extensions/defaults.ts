import { builtInThemes } from '../settings/themes.svelte';
import { locales } from '../settings/preferences.svelte';
import { minimalTheme } from '../icons/themes.svelte';
import { constants as ids } from '../commands/constants';
import type { Command, Extension } from './contributions.svelte';
function action(id: string, run: Command['run']): Command {
    return { id, title: id, menu: false, run };
}
function feature(id: string, ...commands: Command[]): Extension {
    return { id, name: id, commands };
}
export const ExtendsPanel = feature(
    'ExtendsPanel',
    ...[ids.PANEL_TOOLBOX_CLOSE, ids.PANEL_TOOLBOX_RESIZE, ids.PANEL_TOOLBOX_RESTORE_SIZE].map((id) =>
        action(id, (b) => b.controllers.panel.onToolbarClick(id))
    )
);
export const ExtendsEditor = feature(
    'ExtendsEditor',
    action(ids.EDITOR_MENU_CLOSE_OTHERS, (b) => b.active && b.controllers.editor.onCloseOther(b.active)),
    action(
        ids.EDITOR_MENU_CLOSE_TO_LEFT,
        (b) => b.active && b.controllers.editor.onCloseToLeft(b.active)
    ),
    action(
        ids.EDITOR_MENU_CLOSE_TO_RIGHT,
        (b) => b.active && b.controllers.editor.onCloseToRight(b.active)
    ),
    action(ids.EDITOR_MENU_CLOSE_SAVED, (b) => b.controllers.editor.onCloseSaved())
);
export const ExtendsEditorTree = feature(
    'ExtendsEditorTree',
    action(ids.EXPLORER_TOGGLE_SAVE_GROUP, (b) => b.controllers.editorTree.onSaveGroup(b.current)),
    action(ids.EXPLORER_TOGGLE_CLOSE_GROUP_EDITORS, (b) =>
        b.controllers.editorTree.onCloseGroup(b.current)
    ),
    action(ids.EXPLORER_TOGGLE_SAVE_ALL, (b) => b.saveAll()),
    action(ids.EXPLORER_TOGGLE_CLOSE_ALL_EDITORS, async (b) => {
        for (const group of [...b.groups]) {
            await b.controllers.editor.onCloseAll(group);
            if (group.tabs.length) break;
        }
    })
);
export const ExtendsActivityBar = feature(
    'ExtendsActivityBar',
    action(ids.ACTIVITY_BAR_GLOBAL_SETTINGS, (b) => b.controllers.auxiliary.onClick('Settings')),
    action(ids.CONTEXT_MENU_HIDE, (b) => b.layout.setActivityBar(true)),
    action(ids.CONTEXT_MENU_EXPLORER, (b) => b.controllers.activityBar.onClick('Explorer')),
    action(ids.CONTEXT_MENU_SEARCH, (b) => b.controllers.activityBar.onClick('Search'))
);
export const ExtendsExplorer = feature(
    'ExtendsExplorer',
    action(ids.ACTION_QUICK_CREATE_FILE, (b) => b.explorer.create(false)),
    action(ids.ACTION_QUICK_CREATE_FOLDER, (b) => b.explorer.create(true)),
    action(ids.EDITOR_MENU_SHOW_OPENEDITORS, (b) => {
        b.controllers.sidebar.setActive('Explorer');
        b.explorer.hidden.delete(ids.EDITOR_PANEL_ID);
        b.explorer.expanded.add(ids.EDITOR_PANEL_ID);
    })
);
export const ExtendsFolderTree = feature(
    'ExtendsFolderTree',
    ...[
        ids.RENAME_COMMAND_ID,
        ids.DELETE_COMMAND_ID,
        ids.REMOVE_COMMAND_ID,
        ids.DOWNLOAD_COMMAND_ID,
        ids.OPEN_TO_SIDE_COMMAND_ID,
    ].map((id) =>
        action(id, (b, path) => {
            const target = typeof path === 'string' ? path : b.active?.path;
            if (!target) return;
            const folder = b.directories.includes(target);
            const file = b.files.find((item) => item.path === target);
            if (!folder && !file) return;
            if (id === ids.RENAME_COMMAND_ID) return b.controllers.folderTree.rename(target, folder);
            if (id === ids.DOWNLOAD_COMMAND_ID) return file && b.controllers.folderTree.download(file);
            if (id === ids.OPEN_TO_SIDE_COMMAND_ID) return file && b.split(file);
            return b.controllers.folderTree.remove(target, folder);
        })
    )
);
export const ExtendsLocales: Extension = { id: 'ExtendsLocales', contributes: { languages: locales } };
function themes(id: string, ...keys: string[]): Extension {
    return {
        id,
        name: id,
        contributes: { themes: builtInThemes.filter((theme) => keys.includes(theme.id)) },
    };
}
export const defaultColorThemeExtension = themes(
    'theme-defaults',
    'dark',
    'light',
    'darkVS',
    'lightVS',
    'hcBlack'
);
defaultColorThemeExtension.contributes!.iconThemes = [minimalTheme];
export const monokaiColorThemeExtension = themes('theme-monokai', 'monokai');
export const paleNightColorThemeExtension = themes(
    'material-palenight-theme',
    'pale',
    'operator',
    'italic',
    'mild'
);
export const webStormIntelliJExtension = themes('webstorm-intellij-darcula-theme', 'darcula');
export const githubPlusExtension = themes('github-plus-theme', 'github');
export const defaultExtensions: Extension[] = [
    ExtendsPanel,
    ExtendsEditor,
    ExtendsActivityBar,
    ExtendsExplorer,
    ExtendsEditorTree,
    ExtendsLocales,
    defaultColorThemeExtension,
    monokaiColorThemeExtension,
    paleNightColorThemeExtension,
    webStormIntelliJExtension,
    githubPlusExtension,
    ExtendsFolderTree,
];
