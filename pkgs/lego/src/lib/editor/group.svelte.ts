import type { Command } from '../extensions/contributions.svelte';
import type { Document } from '../workspace/documents';
let groupId = 0;
export class Group {
    readonly id = ++groupId;
    actions = $state.raw<Command[]>();
    menus = $state.raw<Command[]>();
    tabs = $state<Document[]>([]);
    active = $state<Document>();
    position = $state('');
    open(file: Document) {
        if (!this.tabs.includes(file)) this.tabs.push(file);
        this.active = file;
    }
    remove(file: Document) {
        const i = this.tabs.indexOf(file);
        if (i < 0) return;
        this.tabs.splice(i, 1);
        if (this.active === file) this.active = this.tabs[i] ?? this.tabs.at(-1);
    }
}
