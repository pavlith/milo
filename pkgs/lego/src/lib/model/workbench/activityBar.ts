import type { Visual, Glyph, IMenuItemProps } from '../../model/items';
import type { HTMLElementProps, UniqueId } from '../../typings';

export enum ActivityBarEvent {
    OnClick = 'activityBar.onClick',
    OnChange = 'activityBar.onChange',
    DataChanged = 'activityBar.data',
    ReRender = 'activityBar.reRender',
}

export interface IActivityBarItem extends HTMLElementProps {
    id: UniqueId;
    name?: Visual;
    hidden?: boolean;
    data?: any;
    icon?: string | Glyph;
    checked?: boolean;
    disabled?: boolean;
    type?: 'normal' | 'global';
    contextMenu?: IActivityMenuItemProps[];
    sortIndex?: number;
    render?: () => Visual;
}

export interface IActivityMenuItemProps extends IMenuItemProps {
    id: UniqueId;
}

export interface IActivityBar {
    data?: IActivityBarItem[];
    contextMenu?: IActivityMenuItemProps[];
    selected?: UniqueId;
}

export class ActivityBarModel implements IActivityBar {
    public data: IActivityBarItem[];
    public contextMenu: IActivityMenuItemProps[];
    public selected: UniqueId;
    constructor(
        data: IActivityBarItem[] = [],
        contextMenu: IActivityMenuItemProps[] = [],
        selected: UniqueId = ''
    ) {
        this.data = data;
        this.contextMenu = contextMenu;
        this.selected = selected;
    }
}
