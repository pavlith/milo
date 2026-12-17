import type { Visual, IActionBarItemProps } from '../../../model/items';
import type { UniqueId } from '../../../typings';

export enum ExplorerEvent {
    onClick = 'explorer.onClick',
    onPanelToolbarClick = 'explorer.onPanelToolbarClick',
    onCollapseChange = 'explorer.onCollapseChange',
    onRemovePanel = 'explorer.onRemovePanel',
    onCollapseAllFolders = 'explorer.onCollapseAllFolders',
}

export type RenderFunctionProps = (props: IExplorerPanelItem) => Visual;
export interface IExplorerPanelItem {
    id: UniqueId;
    name: string;
    sortIndex?: number;
    className?: string;
    toolbar?: IActionBarItemProps[];
    renderPanel?: RenderFunctionProps;
    hidden?: boolean;

    [key: string]: any;
}
export interface IExplorer {
    data: IExplorerPanelItem[];
    headerToolBar?: IActionBarItemProps;
    activePanelKeys?: UniqueId[];
}

export class IExplorerModel implements IExplorer {
    public data: IExplorerPanelItem[];
    public headerToolBar?: IActionBarItemProps;
    public activePanelKeys?: UniqueId[];

    constructor(
        data: IExplorerPanelItem[] = [],
        headerToolBar?: IActionBarItemProps,
        activePanelKeys?: UniqueId[]
    ) {
        this.data = data;
        this.headerToolBar = headerToolBar;
        this.activePanelKeys = activePanelKeys;
    }
}
