import type { WorkbenchState } from '../workbench/state.svelte';
export * from './base';
import { EditorController, EditorTreeController } from './editor';
export * from './editor';
export type IEditorController = EditorController;
export type IEditorTreeController = EditorTreeController;
import { ExplorerController, OutlineController, FolderTreeController } from './explorer';
export * from './explorer';
export type IExplorerController = ExplorerController;
export type IOutlineController = OutlineController;
export type IFolderTreeController = FolderTreeController;
import { ExtensionController } from './extension';
export * from './extension';
export type IExtensionController = ExtensionController;
import { SearchController } from './search';
export * from './search';
export type ISearchController = SearchController;
import {
    ActivityBarController,
    AuxiliaryController,
    LayoutController,
    MenuBarController,
    NotificationController,
    PanelController,
    ProblemsController,
    SettingsController,
    SidebarController,
    StatusBarController,
} from './workbench';
export * from './workbench';
export type IActivityBarController = ActivityBarController;
export type IAuxiliaryController = AuxiliaryController;
export type ILayoutController = LayoutController;
export type IMenuBarController = MenuBarController;
export type INotificationController = NotificationController;
export type IPanelController = PanelController;
export type IProblemsController = ProblemsController;
export type ISettingsController = SettingsController;
export type ISidebarController = SidebarController;
export type IStatusBarController = StatusBarController;
export type ISideBarController = SidebarController;
export function createControllers(bench: WorkbenchState) {
    return {
        editor: new EditorController(bench),
        editorTree: new EditorTreeController(bench),
        explorer: new ExplorerController(bench),
        outline: new OutlineController(bench),
        folderTree: new FolderTreeController(bench),
        extension: new ExtensionController(bench),
        search: new SearchController(bench),
        activityBar: new ActivityBarController(bench),
        auxiliary: new AuxiliaryController(bench),
        layout: new LayoutController(bench),
        menuBar: new MenuBarController(bench),
        notification: new NotificationController(bench),
        panel: new PanelController(bench),
        problems: new ProblemsController(bench),
        settings: new SettingsController(bench),
        sidebar: new SidebarController(bench),
        statusBar: new StatusBarController(bench),
    };
}
export type Controllers = ReturnType<typeof createControllers>;
