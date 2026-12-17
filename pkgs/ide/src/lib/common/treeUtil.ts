import type { UniqueId } from './types';

export interface TreeNode {
    id: UniqueId;
    children?: TreeNode[];
}
export interface IMapNode<T> {
    id: string;
    node: T;
    parent?: string;
    prev?: string;
    next?: string;
    children?: string[];
}

export class TreeViewUtil<T extends TreeNode> {
    readonly obj: T;
    private index = new Map<string, IMapNode<T>>();
    get count() {
        return this.index.size;
    }
    constructor(root: T) {
        this.obj = this.copy(root);
        this.register(this.obj);
    }
    private copy(node: T): T {
        return {
            ...node,
            ...(node.children ? { children: node.children.map((child) => this.copy(child as T)) } : {}),
        };
    }
    private register(node: T, parent?: string) {
        const pending = new Map<string, IMapNode<T>>();
        const visit = (item: T, parent?: string, prev?: string, next?: string): IMapNode<T> => {
            const id = String(item.id);
            if (this.index.has(id) || pending.has(id)) throw Error('Duplicate tree id: ' + id);
            const children = item.children?.map((child) => String(child.id));
            const entry = { id, node: item, parent, prev, next, children };
            pending.set(id, entry);
            item.children?.forEach((child, i) =>
                visit(child as T, id, children?.[i - 1], children?.[i + 1])
            );
            return entry;
        };
        const root = visit(node, parent);
        pending.forEach((value, key) => this.index.set(key, value));
        return root;
    }
    getHashMap = (id: UniqueId) => this.index.get(String(id)) ?? null;
    getNode = (id: UniqueId) => this.getHashMap(id)?.node ?? null;
    updateNode = (id: UniqueId, extra: Partial<Omit<T, 'id' | 'children'>>) => {
        const node = this.getNode(id);
        if (!node) return null;
        for (const [key, value] of Object.entries(extra))
            if (key !== 'id' && key !== 'children' && key !== '__proto__') Reflect.set(node, key, value);
        return node;
    };
    private relink(parent: IMapNode<T>) {
        const ids = parent.children ?? [];
        ids.forEach((id, i) => {
            const child = this.index.get(id)!;
            child.prev = ids[i - 1];
            child.next = ids[i + 1];
        });
    }
    removeNode = (id: UniqueId) => {
        const entry = this.getHashMap(id);
        if (entry?.parent === undefined) return null;
        const parent = this.index.get(entry.parent)!;
        const i = parent.children!.indexOf(entry.id);
        parent.node.children!.splice(i, 1);
        parent.children!.splice(i, 1);
        const remove = (key: string) => {
            this.index.get(key)?.children?.forEach(remove);
            this.index.delete(key);
        };
        remove(entry.id);
        this.relink(parent);
        return entry.node;
    };
    insertNode = (obj: T, parentId: UniqueId, i: number) => {
        const parent = this.getHashMap(parentId);
        if (!parent) return null;
        const entry = this.register(this.copy(obj), parent.id);
        (parent.node.children ??= []).splice(i, 0, entry.node);
        (parent.children ??= []).splice(i, 0, entry.id);
        this.relink(parent);
        return entry;
    };
    private adjacent(obj: T, dest: UniqueId, offset: number) {
        const item = this.getHashMap(dest);
        if (item?.parent === undefined) return null;
        return this.insertNode(
            obj,
            item.parent,
            this.index.get(item.parent)!.children!.indexOf(item.id) + offset
        );
    }
    insertBefore = (obj: T, dest: UniqueId) => this.adjacent(obj, dest, 0);
    insertAfter = (obj: T, dest: UniqueId) => this.adjacent(obj, dest, 1);
    prepend = (obj: T, dest: UniqueId) => this.insertNode(obj, dest, 0);
    append = (obj: T, dest: UniqueId) =>
        this.insertNode(obj, dest, this.getHashMap(dest)?.children?.length ?? 0);
}
