// Public entry points for Svelte and imperative hosts.
export { default as Workbench } from './workbench/Workbench.svelte';
export { WorkbenchState } from './workbench/state.svelte';
export { createWorkbench, WorkbenchRuntime, create, Instance, type Config } from './core/provider';
export { useWorkbench, provideWorkbench, getMolecule } from './core/context';
export { createWorkbenchAPI, type WorkbenchAPI, createServices, type Molecule } from './core/api';
export { Lifetime } from './core/lifetime';
export { Events, type WorkbenchEvents } from './core/events';
export { language, type Workspace, type WorkspaceChange, type Document } from './workspace/documents';

// Editor, workbench and extension contracts.
export { Group } from './editor/group.svelte';
export { EditorState, type EditorTarget } from './editor/state.svelte';
export { DiagnosticsState } from './workbench/diagnostics.svelte';
export type { EditorTab } from './editor/editor-api';
export { Editors, monaco } from './editor/monaco';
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
export { createSettings, parseSettings, flatObject, normalizeFlatObject } from './settings/settings';
export * as component from './components';
export type { MenuGroup } from './commands/menu.svelte';
export { Keybindings, type KeyStroke } from './commands/keybindings.svelte';
export { ActivityBar, type Activity } from './workbench/activity.svelte';
export type { ProblemSource } from './workbench/problems';
export { Builtin, type BuiltinName } from './core/builtin.svelte';
export * as workbench from './workbench';
export * as common from './common';
export { __DEVELOPMENT__, type LiteralUnion, type UniqueId, type HTMLElementProps } from './typings';
export * as controller from './controller';
export * as extensions from './extensions';
export * as i18n from './i18n';
export * as icons from './icons';
export * as model from './model';
export { createControllers, type Controllers } from './controller';
export { defaultExtensions } from './extensions';
export { LocaleService, Localize, localize } from './i18n';

export { Provider } from './provider';
export * as molecule from './molecule.api';
export * as services from './services';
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
export * as default from './molecule.api';
