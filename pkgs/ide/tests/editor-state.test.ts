import { describe, expect, it } from 'vitest';
import { Events } from '../src/lib/core/events';
import { EditorState } from '../src/lib/editor/state.svelte';
import { Group } from '../src/lib/editor/group.svelte';
import { WorkbenchState } from '../src/lib/workbench/state.svelte';

const create = () => new WorkbenchState({
    name: 'Test',
    files: [{ path: 'a', value: 'A' }, { path: 'b', value: 'B' }],
});

describe('EditorState', () => {
    it('can manage editor groups without a workbench or Monaco instance', () => {
        const events = new Events(() => {});
        const state = new EditorState(events);
        const file = { path: 'a', value: 'A' };
        const first = state.current;
        state.open(file);
        state.split();
        expect(state.groups).toHaveLength(2);
        expect(state.current).not.toBe(first);
        expect(state.current.active).toEqual(file);
        expect(state.detach(state.current.active!)).toBe(true);
        expect(state.current).toBe(first);
        expect(state.groups).toHaveLength(1);
    });

    it('ignores stale groups without removing a valid group', () => {
        const bench = create();
        const file = bench.active!;
        const stale = new Group();
        stale.open(file);
        bench.split();
        const groups = [...bench.groups];
        expect(bench.editorState.move(file, stale, bench.current, 0)).toBe(false);
        expect(bench.editorState.focus(stale)).toBe(false);
        expect(bench.editorState.detach(file, stale)).toBe(false);
        expect(bench.groups).toEqual(groups);
        expect(bench.current).toBe(groups[1]);
        bench.disposeRegistrations();
    });

    it('moves a tab and removes the now empty source group', () => {
        const bench = create();
        const first = bench.current;
        const [a, b] = bench.files;
        bench.split(b);
        const second = bench.current;
        bench.moveTab(a, first, second, 0);
        expect(bench.groups).toEqual([second]);
        expect(bench.tabs).toEqual([a, b]);
        expect(bench.active).toBe(a);
        bench.disposeRegistrations();
    });

    it('clears navigation to an editor group that is removed', () => {
        const bench = create();
        bench.split();
        bench.jump(bench.active!, 2);
        expect(bench.target?.group).toBe(bench.current);
        bench.close(bench.active!);
        expect(bench.target).toBeUndefined();
        expect(bench.groups).toHaveLength(1);
        bench.disposeRegistrations();
    });

    it('does not discard dirty text when another group opens during confirmation', async () => {
        const bench = create();
        const file = bench.active!;
        const first = bench.current;
        file.value = 'unsaved';
        const pending = bench.requestClose(file, first);
        bench.split(file);
        bench.dialogs.finish('yes');
        expect(await pending).toBe(true);
        expect(file.value).toBe('unsaved');
        expect(bench.dirty(file)).toBe(true);
        expect(bench.groups).toHaveLength(1);
        bench.disposeRegistrations();
    });
});

describe('DiagnosticsState', () => {
    it('remaps model and source diagnostics on rename, then removes deleted-file diagnostics', async () => {
        const bench = create();
        const file = bench.files[0];
        const issue = { path: file.path, file, line: 1, severity: 'error' as const, message: 'Test' };
        bench.diagnostics.setModel(file, [issue]);
        bench.api.problems.add('test', [issue, { ...issue, file: undefined, path: 'b' }]);
        expect(bench.problems).toHaveLength(3);
        expect(await bench.change('rename', 'a', false, 'renamed')).toBe(true);
        expect(bench.problems.map((item) => item.path)).toEqual(['renamed', 'renamed', 'b']);
        expect(await bench.change('delete', 'renamed')).toBe(true);
        expect(bench.problems.map((item) => item.path)).toEqual(['b']);
        bench.disposeRegistrations();
        expect(bench.problems).toEqual([]);
    });

    it('clears only the requested source and leaves model diagnostics intact', () => {
        const bench = create();
        const file = bench.files[0];
        const issue = { path: file.path, line: 1, severity: 'warning' as const, message: 'Test' };
        bench.diagnostics.setModel(file, [issue]);
        bench.api.problems.add('first', [issue]);
        bench.api.problems.add('second', [issue]);
        bench.api.problems.remove('first');
        expect(bench.problems).toHaveLength(2);
        bench.api.problems.reset();
        expect(bench.problems).toEqual([issue]);
        bench.disposeRegistrations();
    });
});
