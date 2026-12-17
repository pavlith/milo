import type { Problem } from '../extensions/contributions.svelte';
import type { WorkbenchState } from './state.svelte';

export interface ProblemSource {
    id: string;
    items: Problem[];
}
export function createProblems(bench: WorkbenchState) {
    function add(source: string | ProblemSource | ProblemSource[], items?: Problem[]) {
        if (typeof source === 'string') {
            if (!items) throw Error('Missing diagnostics for ' + source);
            bench.diagnostics.sources.set(source, items);
        } else
            for (const group of Array.isArray(source) ? source : [source])
                bench.diagnostics.sources.set(group.id, group.items);
    }
    return {
        add,
        update: add,
        remove(ids: string | string[]) {
            for (const id of Array.isArray(ids) ? ids : [ids]) bench.diagnostics.sources.delete(id);
        },
        getAll: () => bench.diagnostics.items,
        reset: () => bench.diagnostics.sources.clear(),
        toggleProblems() {
            if (bench.panel && bench.panelTab === 'Problems') bench.panel = false;
            else bench.showPanel('Problems');
        },
        onSelect: bench.events.listen('problem'),
        select(problem: Problem) {
            const file = problem.file ?? bench.files.find((file) => file.path === problem.path);
            if (file) bench.jump(file, problem.line, problem.column);
            bench.events.emit('problem', problem);
        },
    };
}
