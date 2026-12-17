import type { WorkbenchState } from './state.svelte';
export interface Notice {
    id: string | number;
    value: string;
    status?: 'read' | 'unread';
}
export class Notifications {
    items = $state<Notice[]>([]);
    unread = $derived(this.items.filter((item) => item.status !== 'read').length);
    private counter = 0;
    constructor(private bench: WorkbenchState) {}
    add(input: string | Notice | Notice[]) {
        const notices =
            typeof input === 'string'
                ? [{ id: 'notice-' + ++this.counter, value: input }]
                : Array.isArray(input)
                  ? input
                  : [input];
        for (const notice of notices) {
            this.remove(notice.id);
            this.items.unshift({
                ...notice,
                status: this.bench.panel && this.bench.panelTab === 'Notifications' ? 'read' : 'unread',
            });
            this.bench.events.emit('notify', notice.value);
        }
        return notices;
    }
    remove(id: Notice['id']) {
        this.items = this.items.filter((item) => item.id !== id);
    }
    update(notice: Notice) {
        const item = this.items.find((item) => item.id === notice.id);
        if (item) Object.assign(item, notice);
    }
    onAdd(fn: (message: string) => void) {
        return this.bench.events.on('notify', fn);
    }
    markRead() {
        for (const item of this.items) item.status = 'read';
    }
    toggleNotification() {
        if (this.bench.panel && this.bench.panelTab === 'Notifications') this.bench.panel = false;
        else this.bench.showPanel('Notifications');
    }
    clear() {
        this.items = [];
    }
    reset() {
        this.clear();
        if (this.bench.panelTab === 'Notifications') this.bench.panel = false;
    }
}
