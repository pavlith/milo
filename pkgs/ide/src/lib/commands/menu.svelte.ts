import { SvelteMap, SvelteSet } from 'svelte/reactivity';
import type { Command } from '../extensions/contributions.svelte';

export interface MenuGroup {
    id: string;
    title: string;
    items: Command[];
}
export class Menus {
    private replacement = $state.raw<MenuGroup[]>();
    private removed = new SvelteSet<string>();
    private edits = new SvelteMap<string, Partial<Command>>();
    private additions = new SvelteMap<string, { item: Command; parent: string }>();
    constructor(private defaults: () => MenuGroup[]) {}
    groups = $derived.by(() => {
        const apply = (items: Command[], parent: string): Command[] => {
            const extra = [...this.additions.values()]
                .filter((entry) => entry.parent === parent)
                .map((entry) => entry.item);
            return [...items, ...extra]
                .filter((item) => !this.removed.has(item.id))
                .map((item) => {
                    const next = { ...item, ...this.edits.get(item.id) };
                    return next.children ? { ...next, children: apply(next.children, next.id) } : next;
                });
        };
        return (this.replacement ?? this.defaults())
            .filter((menu) => !this.removed.has(menu.id))
            .map((menu) => ({
                ...menu,
                title: this.edits.get(menu.id)?.title ?? menu.title,
                items: apply(menu.items, menu.id),
            }));
    });
    all = $derived.by(() => {
        const result: Command[] = [];
        function visit(items: Command[]) {
            for (const item of items) {
                result.push(item);
                if (item.children) visit(item.children);
            }
        }
        for (const menu of this.groups) visit(menu.items);
        return result;
    });
    getMenuById(id: string) {
        return this.groups.find((menu) => menu.id === id) ?? this.all.find((item) => item.id === id);
    }
    setMenus(groups: MenuGroup[]) {
        this.reset();
        this.replacement = groups;
    }
    append(item: Command, parent: string = typeof item.menu === 'string' ? item.menu : 'View') {
        const target = this.getMenuById(parent);
        if (!target || !('items' in target || target.children)) throw Error('Unknown menu: ' + parent);
        if (this.getMenuById(item.id) || parent === item.id)
            throw Error('Duplicate menu item: ' + item.id);
        this.removed.delete(item.id);
        const entry = { item, parent };
        this.additions.set(item.id, entry);
        return {
            dispose: () => {
                if (this.additions.get(item.id) === entry) this.remove(item.id);
            },
        };
    }
    remove(id: string) {
        if (!this.additions.delete(id)) this.removed.add(id);
        this.edits.delete(id);
        for (const [key, entry] of [...this.additions]) if (entry.parent === id) this.remove(key);
    }
    update(id: string, patch: Partial<Command>) {
        if (!this.getMenuById(id)) throw Error('Unknown menu item: ' + id);
        this.edits.set(id, { ...this.edits.get(id), ...patch, id });
    }
    reset() {
        this.replacement = undefined;
        this.edits.clear();
        this.additions.clear();
        this.removed.clear();
    }
}
