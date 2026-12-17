import type { Visual } from '../../model/items';
import type { UniqueId } from '../../typings';

export interface ISidebarPane {
    id: UniqueId;
    title?: string;
    render?: () => Visual;
}

export interface ISidebar {
    current: UniqueId;
    panes: ISidebarPane[];
}

export class SidebarModel implements ISidebar {
    public current: UniqueId;
    public panes: ISidebarPane[];

    constructor(panes: ISidebarPane[] = [], selected: UniqueId = '') {
        this.panes = panes;
        this.current = selected;
    }
}
