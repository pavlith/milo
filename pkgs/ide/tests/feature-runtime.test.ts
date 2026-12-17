import { describe, expect, it } from 'vitest';
import { WorkbenchState } from '../src/lib/workbench/state.svelte';

const create = () => new WorkbenchState({
    name: 'Test',
    files: [{ path: 'a', value: 'foo' }, { path: 'b', value: 'foo' }],
});

describe('Feature runtime', () => {
    it('moves a file through explorer and emits its new path', async () => {
        const bench = create();
        const calls: string[][] = [];
        bench.events.on('drop', (from, to) => calls.push([from, to]));
        expect(await bench.explorer.move('a', 'folder', false)).toBe(true);
        expect(bench.files[0].path).toBe('folder/a');
        expect(calls).toEqual([['a', 'folder/a']]);
        bench.disposeRegistrations();
    });

    it('opens modified files on confirmed replace all', async () => {
        const bench = create();
        bench.search.query = 'foo';
        bench.search.replacement = 'bar';
        const pending = bench.replaceAllMatches();
        bench.dialogs.finish('yes');
        await pending;
        expect(bench.files.map((file) => file.value)).toEqual(['bar', 'bar']);
        expect(bench.tabs).toHaveLength(2);
        bench.disposeRegistrations();
    });

    it('does not replace a different query after confirmation', async () => {
        const bench = create();
        bench.search.query = 'foo';
        bench.search.replacement = 'bar';
        const pending = bench.replaceAllMatches();
        bench.search.replacement = 'changed';
        bench.dialogs.finish('yes');
        await pending;
        expect(bench.files.map((file) => file.value)).toEqual(['foo', 'foo']);
        bench.disposeRegistrations();
    });

    it('does not accept late event subscriptions or dialogs after disposal', async () => {
        const bench = create();
        let calls = 0;
        bench.events.on('notify', () => calls++);
        bench.disposeRegistrations();
        bench.events.on('notify', () => calls++);
        bench.events.emit('notify', 'late');
        expect(calls).toBe(0);
        expect(await bench.dialogs.confirm('late')).toBe(false);
        expect(await bench.dialogs.prompt('late')).toBeNull();
    });

    it('retains the panel lifecycle when called directly', () => {
        const bench = create();
        bench.showPanel('Output');
        bench.api.panel.appendOutput('hello');
        bench.api.panel.runToolbarAction('clear');
        expect(bench.output).toEqual([]);
        bench.api.panel.toggleMaximize();
        expect(bench.maximized).toBe(true);
        bench.api.panel.close();
        expect(bench.panel).toBe(false);
        bench.disposeRegistrations();
    });
});
