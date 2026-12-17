import type { Visual } from '../../model/items';
import type { UniqueId } from '../../typings';

export enum AuxiliaryEventKind {
    onTabClick = 'AuxiliaryBar.onClick',
}

export type IAuxiliaryBarMode = 'default' | 'tabs';

export type IAuxiliaryData = { key: UniqueId; title: Visual };

export interface IAuxiliaryBar {
    mode: IAuxiliaryBarMode;
    data: IAuxiliaryData[];
    current?: UniqueId;
    children?: Visual;
}

export class AuxiliaryModel implements IAuxiliaryBar {
    public mode: IAuxiliaryBarMode = 'default';
    public children: Visual;
    public data: IAuxiliaryData[] = [];
    public current?: UniqueId;
    constructor(
        mode: IAuxiliaryBarMode = 'default',
        data: IAuxiliaryData[] = [],
        current?: UniqueId,
        children?: Visual
    ) {
        this.mode = mode;
        this.children = children;
        this.data = data;
        this.current = current;
    }
}
