import type { Component, Snippet } from 'svelte';
import type { UniqueId } from '../typings';
export type Glyph = Component<{ class?: string }>;
export type Visual = string | number | Snippet | Component | null | undefined;
export interface IMenuItemProps {
    id?: UniqueId;
    name?: string;
    title?: string;
    icon?: string | Glyph;
    disabled?: boolean;
    checked?: boolean;
    keybinding?: string;
    data?: IMenuItemProps[];
    onClick?: (item: IMenuItemProps) => void;
}
export type ISubMenuProps = IMenuItemProps;
export type IActionBarItemProps = IMenuItemProps;
export interface ITabProps<T = unknown> {
    id: UniqueId;
    name?: string;
    icon?: string | Glyph;
    data?: T;
    closable?: boolean;
    editable?: boolean;
    renderPane?: (tab: ITabProps<T>) => Visual;
}
export interface ITabsProps {
    data?: ITabProps<any>[];
    activeTab?: UniqueId;
}
export interface IBreadcrumbItemProps {
    id: UniqueId;
    name: string;
    icon?: string | Glyph;
}
export type InfoTypeEnum = 'info' | 'warning' | 'error';
export interface ITreeNodeItemProps<T = unknown> {
    id: UniqueId;
    name?: string;
    icon?: string | Glyph;
    disabled?: boolean;
    isLeaf?: boolean;
    isEditable?: boolean;
    children?: ITreeNodeItemProps<T>[];
    data?: T;
}
