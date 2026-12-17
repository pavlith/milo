import type { Visual, Glyph, ISubMenuProps, IMenuItemProps } from '../../model/items';
import type { UniqueId } from '../../typings';
import type { MenuBarMode } from './layout';

export enum MenuBarEvent {
    onSelect = 'menuBar.onSelect',
    onChangeMode = 'menuBar.onChangeMode',
}

export interface IMenuBarItem {
    id?: UniqueId;
    name?: string;
    icon?: string | Glyph;
    data?: ISubMenuProps[];
    render?: (data: IMenuItemProps) => Visual;
    disabled?: boolean;
}

export interface IMenuBar {
    data: IMenuBarItem[];
    mode?: keyof typeof MenuBarMode;
    logo?: Visual;
}
export class MenuBarModel implements IMenuBar {
    public data: IMenuBarItem[];

    constructor(data: IMenuBarItem[] = []) {
        this.data = data;
    }
}
