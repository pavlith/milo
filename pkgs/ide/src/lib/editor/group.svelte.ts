import type { Command } from '../extensions/contributions.svelte';
import type { Document } from '../workspace/documents';
import type { EditorGroup } from '../../runtime/editors/model';

/** File presentation over a universal group; owns no tabs or selection. */
export class Group {
    actions = $state.raw<Command[]>();
    menus = $state.raw<Command[]>();
    position = $state('');
    constructor(
        readonly id: string,
        private readonly snapshot: () => EditorGroup | undefined,
        private readonly document: (resource: string) => Document | undefined,
    ) {}
    get tabs(): Document[] {
        return (this.snapshot()?.tabs ?? []).flatMap(tab => {
            const file = tab.resource && this.document(tab.resource);
            return file ? [file] : [];
        });
    }
    get active() {
        const group = this.snapshot();
        const resource = group?.tabs.find(tab => tab.id === group.activeId)?.resource;
        return resource ? this.document(resource) : undefined;
    }
}
