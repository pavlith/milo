// Public entry points for Svelte and imperative hosts.
export { default as Workbench } from './workbench/Workbench.svelte';
export { WorkbenchState } from './workbench/state.svelte';
export { createWorkbench, WorkbenchRuntime, type Config } from './core/provider';
export { useWorkbench, provideWorkbench } from './core/context';
export { createWorkbenchAPI, type WorkbenchAPI } from './core/api';
export { Lifetime } from './core/lifetime';
export { Events, type WorkbenchEvents } from './core/events';
export { language, type Workspace, type WorkspaceChange, type Document } from './workspace/documents';

// Editor, workbench and extension contracts.
export { Group } from './editor/group.svelte';
export { EditorState, type EditorTarget } from './editor/state.svelte';
export { DiagnosticsState } from './workbench/diagnostics.svelte';
export type { EditorTab } from './editor/editor-api';
export { Editors, loadMonaco } from './editor/monaco.svelte';
export { Commands } from './commands/registry.svelte';
export { constants } from './commands/constants';
export { Explorer, type ExplorerPanel, type OutlineEntry } from './explorer/state.svelte';
export { Search, type SearchOptions, type Match } from './search/state.svelte';
export { Layout, type Direction, type PaneSize } from './workbench/layout.svelte';
export { Dialogs } from './workbench/dialogs.svelte';
export { Notifications, type Notice } from './workbench/notifications.svelte';
export {
    Contributions,
    type Command,
    type Extension,
    type ExtensionLifetime,
    type View,
    type EditorView,
    type Problem,
} from './extensions/contributions.svelte';
export { Preferences, locales, type Locale, type Settings } from './settings/preferences.svelte';
export { Themes, type ColorTheme } from './settings/themes.svelte';
export { convertToCSSVars, getThemeData, type ThemeSource } from './settings/theme-data';
export type { IconTheme, FileKind } from './icons/themes.svelte';
export { createSettings, parseSettings, flatObject, normalizeFlatObject } from './settings/settings';
export * as component from './components';
export type { MenuGroup } from './commands/registry.svelte';
export { Keybindings, type KeyStroke } from '../runtime/actions/keybindings.svelte';
export { ActivityBar, type Activity } from './workbench/activity.svelte';
export type { ProblemSource } from './workbench/problems';
export { Builtin, type BuiltinName } from './core/builtin.svelte';
export * as workbench from './workbench';
export * as common from './common';
export { __DEVELOPMENT__, type LiteralUnion, type UniqueId, type HTMLElementProps } from './typings';
export * as extensions from './extensions';
export * as i18n from './i18n';
export * as icons from './icons';
export { defaultExtensions } from './extensions';
export { LocaleService, Localize, localize } from './i18n';

export { Provider } from './provider';
export * as svelte from './svelte';
export * as monacoIntegration from './monaco';
export {
    createMonacoService,
    Action2,
    registerAction2,
    KeyChord,
    KeybindingWeight,
    type IMonacoService,
} from './monaco';

export {
    UserThemes,
    UserThemeError,
    parseUserThemeFile,
    type ThemeStorage,
    type UserThemeSnapshot,
} from './settings/user-themes.svelte';

export {
    parseWorkbenchLayout,
    type WorkbenchLayoutSnapshot,
    type LayoutStorage,
} from './layout/persistence';

export { browserWorkspace } from './provider/browser-workspace';

export { default as WorkbenchShell } from '../desktop/components/workbench-shell.svelte';
export { default as CommandCenter } from '../desktop/components/command.svelte';
export { CommandPicker as CommandSurface } from '@milo-platform/ui/command';
export { AppearanceRuntime, provideAppearance, useAppearance } from './settings/appearance.svelte';
export { default as AppearanceSettings } from './settings/AppearanceSettings.svelte';
export { default as AppearanceLifecycle } from './settings/AppearanceLifecycle.svelte';
