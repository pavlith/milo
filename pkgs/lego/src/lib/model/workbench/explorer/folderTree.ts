import type { Visual, Glyph, ITreeNodeItemProps, IMenuItemProps } from '../../../model/items';
import type { UniqueId } from '../../../typings';

export enum FileTypes {
    File = 'File',
    Folder = 'Folder',
    RootFolder = 'RootFolder',
}

export type FileType = keyof typeof FileTypes;

export enum FolderTreeEvent {
    onSelectFile = 'folderTree.onSelectFile',
    onDelete = 'folderTree.onDelete',
    onRename = 'folderTree.onRename',
    onUpdateFileName = 'folderTree.onUpdateFileName',
    onRightClick = 'folderTree.onRightClick',
    onContextMenuClick = 'folderTree.onContextMenuClick',
    onCreate = 'folderTree.onCreate',
    onLoadData = 'folderTree.onLoadData',
    onDrop = 'folderTree.onDrop',
    onExpandKeys = 'folderTree.onExpandKeys',
}

export interface IFolderInputEvent {
    onFocus: () => void;
    setValue: (value: string) => void;
}

export interface IFolderTreeSubItem {
    data?: IFolderTreeNodeProps[];
    contextMenu?: IMenuItemProps[];
    folderPanelContextMenu?: IMenuItemProps[];
    current?: IFolderTreeNodeProps | null;
    expandKeys?: UniqueId[];
    loadedKeys?: string[];
}
export interface IFolderTree {
    folderTree?: IFolderTreeSubItem;
    entry?: Visual;
    autoSort?: boolean;
}

export interface IFolderTreeNodeProps extends ITreeNodeItemProps<any> {
    location?: string;
    content?: string;
    fileType?: FileType;
    children?: IFolderTreeNodeProps[];
}

export class TreeNodeModel implements IFolderTreeNodeProps {
    id: UniqueId;
    name?: string;
    location?: string;
    isLeaf?: boolean;
    fileType: FileType = FileTypes.File;
    children?: IFolderTreeNodeProps[];
    icon?: string | Glyph;
    isEditable?: boolean;
    content?: string;

    data?: any;

    constructor(props: IFolderTreeNodeProps) {
        const {
            id,
            name = '',
            location = '',
            fileType = FileTypes.File,
            children = [],
            icon = '',
            isEditable = false,
            content = '',
            isLeaf = fileType === FileTypes.File,
            data,
        } = props;
        this.fileType = fileType;
        this.isEditable = isEditable;
        this.name = name;
        this.id = id;
        this.location = location;
        this.children = children;
        this.icon = icon;
        this.content = content;
        this.data = data;
        this.isLeaf = isLeaf;
    }
}

export class IFolderTreeModel implements IFolderTree {
    public folderTree: IFolderTreeSubItem;
    public entry: Visual;
    public autoSort: boolean;

    constructor(
        folderTree: IFolderTreeSubItem = {
            contextMenu: [],
            current: null,
            folderPanelContextMenu: [],
            data: [],
            expandKeys: [],
        },
        autoSort: boolean = false,
        entry?: Visual
    ) {
        this.folderTree = folderTree;
        this.entry = entry;
        this.autoSort = autoSort;
    }
}
