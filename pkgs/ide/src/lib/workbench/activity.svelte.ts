import { SvelteMap, SvelteSet } from 'svelte/reactivity';
import type { Command } from '../extensions/contributions.svelte';
import type { WorkbenchState } from './state.svelte';

export interface Activity {
    id: string;
    title: string;
    icon?: string | import('svelte').Component<{ class?: string }>;
    order?: number;
    run?: (bench: WorkbenchState) => void;
}
export class ActivityBar {
    private custom = new SvelteMap<string, Activity>();
    hidden = new SvelteSet<string>();
    context = new SvelteMap<string, Command>();
    constructor(private bench: WorkbenchState) {}
    items = $derived.by(() => {
        const b = this.bench;
        const entries = new Map<string, Activity>();
        if (b.builtin.enabled('builtInExplorerActivityItem'))
            entries.set('Explorer', { id: 'Explorer', title: b.prefs.t('sidebar.explore.title') });
        if (b.builtin.enabled('builtInSearchActivityItem'))
            entries.set('Search', { id: 'Search', title: b.prefs.t('sidebar.search.title') });
        for (const view of b.extensions.area('sidebar'))
            entries.set(view.id, { id: view.id, title: view.title, order: view.order });
        for (const item of this.custom.values()) entries.set(item.id, item);
        return [...entries.values()].sort((a, b) => (a.order ?? 0) - (b.order ?? 0));
    });
    getAll() {
        return this.items.filter((item) => !this.hidden.has(item.id));
    }
    add(data: Activity | Activity[], active = false) {
        for (const item of Array.isArray(data) ? data : [data]) {
            this.custom.set(item.id, item);
            this.hidden.delete(item.id);
            if (active) this.setActive(item.id);
        }
    }
    remove(ids: string | string[]) {
        for (const id of Array.isArray(ids) ? ids : [ids]) {
            this.custom.delete(id);
            this.hidden.add(id);
            if (this.bench.view === id) this.bench.view = null;
        }
    }
    setActive(id?: string) {
        this.bench.view = id ?? null;
    }
    toggleBar(id: string) {
        const item = this.custom.get(id);
        if (item?.run) {
            this.bench.events.emit('activity', id);
            item.run(this.bench);
        } else this.bench.toggleView(id);
    }
    toggleContextMenuChecked(id: string) {
        if (!this.hidden.delete(id)) {
            this.hidden.add(id);
            if (this.bench.view === id) this.bench.view = null;
        }
    }
    addContextMenu(input: Command | Command[]) {
        for (const item of Array.isArray(input) ? input : [input]) this.context.set(item.id, item);
    }
    removeContextMenu(input: string | string[]) {
        for (const id of Array.isArray(input) ? input : [input]) this.context.delete(id);
    }
    onClick(fn: (id: string) => void) {
        return this.bench.events.on('activity', fn);
    }
    onChange(fn: (id: string | null) => void) {
        return this.bench.events.on('view', fn);
    }
    reset() {
        this.custom.clear();
        this.hidden.clear();
        this.context.clear();
        this.bench.view = 'Explorer';
    }
}
