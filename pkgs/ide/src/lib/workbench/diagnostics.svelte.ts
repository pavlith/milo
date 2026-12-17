import { SvelteMap } from 'svelte/reactivity';
import type { Problem } from '../extensions/contributions.svelte';
import type { Document } from '../workspace/documents';

/** Keeps model diagnostics and extension-owned diagnostics independent. */
export class DiagnosticsState {
    readonly models = new SvelteMap<Document, Problem[]>();
    readonly sources = new SvelteMap<string, Problem[]>();
    items = $derived([...this.models.values(), ...this.sources.values()].flat());

    setModel(file: Document, items: Problem[]) {
        if (items.length) this.models.set(file, items);
        else this.models.delete(file);
    }

    removeModel(file: Document) {
        this.models.delete(file);
    }

    remap(removed: Document[], pathFor: (path: string) => string | undefined, settingsFile: Document) {
        for (const file of removed) this.models.delete(file);
        for (const [file, items] of this.models) {
            if (items.some((item) => item.path !== file.path))
                this.models.set(file, items.map((item) => ({ ...item, path: file.path })));
        }
        const deleted = new Set(removed);
        for (const [id, items] of [...this.sources]) {
            this.sources.set(id, items.flatMap((item) => {
                if (item.file === settingsFile) return [item];
                if (item.file && deleted.has(item.file)) return [];
                const path = pathFor(item.path);
                return path === undefined ? [] : [{ ...item, path }];
            }));
        }
    }

    clear() {
        this.models.clear();
        this.sources.clear();
    }
}
