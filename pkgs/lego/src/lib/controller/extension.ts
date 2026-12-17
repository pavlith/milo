import { Controller } from './base';
import { defaultExtensions } from '../extensions/defaults';
import type { Extension } from '../extensions/contributions.svelte';
export class ExtensionController extends Controller {
    initView(items: Extension[] = this.bench.workspace.extensions ?? []) {
        const bench = this.bench;
        const extensions = new Map([...defaultExtensions, ...items].map((ext) => [ext.id, ext]));
        const ordered = [...extensions.values()].sort(
            (a, b) => Number(!!b.contributes?.languages) - Number(!!a.contributes?.languages)
        );
        for (const item of ordered) {
            if (bench.extensions.loaded.has(item.id)) continue;
            try {
                bench.extensions.load(item, bench);
            } catch (error) {
                bench.notify(String(error));
            }
        }
        if (!bench.builtin.enabled('builtInExplorerActivityItem') && bench.view === 'Explorer')
            bench.view = null;
    }
}
