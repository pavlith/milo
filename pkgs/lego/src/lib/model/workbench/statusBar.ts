import type { Visual, IMenuItemProps } from '../../model/items';
import type { HTMLElementProps, UniqueId } from '../../typings';

export enum Float {
    left = 'left',
    right = 'right',
}

export interface IStatusBarItem<T = any> extends HTMLElementProps {
    id: UniqueId;
    sortIndex?: number;
    data?: T;
    onClick?(e: MouseEvent, item?: IStatusBarItem): void;
    render?: (item: IStatusBarItem) => Visual;
    name?: string;
}

export interface IStatusBar {
    rightItems: IStatusBarItem[];
    leftItems: IStatusBarItem[];
    contextMenu?: IMenuItemProps[];
}

export enum StatusBarEvent {
    onClick = 'statusBar.onClick',
    DataChanged = 'statusBar.data',
}

export class StatusBarModel implements IStatusBar {
    public leftItems: IStatusBarItem[] = [];
    public rightItems: IStatusBarItem[] = [];
    public contextMenu: IMenuItemProps[];

    constructor(
        leftItems: IStatusBarItem[] = [],
        rightItems: IStatusBarItem[] = [],
        contextMenu: IMenuItemProps[] = []
    ) {
        this.leftItems = leftItems;
        this.rightItems = rightItems;
        this.contextMenu = contextMenu;
    }
}
