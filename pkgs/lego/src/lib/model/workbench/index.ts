import type { IActivityBar } from './activityBar';
import type { IMenuBar } from './menuBar';
import type { IPanel } from './panel';
import type { ISidebar } from './sidebar';
import type { IStatusBar } from './statusBar';

export * from './activityBar';
export * from './auxiliaryBar';
export * from './editor';
export * from './sidebar';
export * from './statusBar';
export * from './menuBar';
export * from './explorer/explorer';
export * from './explorer/folderTree';
export * from './explorer/editorTree';
export * from './search';
export * from './panel';
export interface IWorkbench {
    panel: IPanel;
    activityBar: IActivityBar;
    menuBar: IMenuBar;
    statusBar: IStatusBar;
    sidebar: ISidebar;
}
