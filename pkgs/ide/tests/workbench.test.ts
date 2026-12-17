import { expect, it } from 'vitest';
import { WorkbenchState } from '../src/lib/workbench/state.svelte';
import { type Workspace } from '../src/lib/workspace/documents';

function create(save: Workspace['save'] = () => {}) {
    return new WorkbenchState({
        name: 'demo',
        files: [
            { path: 'a', value: 'A' },
            { path: 'b', value: 'B' },
        ],
        save,
    });
}

it('opens one tab per path and selects a remaining tab on close', () => {
    const bench = create();
    const [a, b] = bench.files;
    bench.open(b);
    bench.open(b);
    expect(bench.tabs).toHaveLength(2);
    bench.close(b);
    expect(bench.active).toBe(a);
    bench.close(a);
    expect(bench.active).toBeUndefined();
});

it('searches unsaved content and keeps dirty tabs open', async () => {
    const bench = create();
    const file = bench.files[0];
    bench.query = 'test';
    expect(bench.matches).toHaveLength(0);
    file.value = 'first\nTest';
    expect(bench.matches[0].line).toBe(2);
    expect(bench.close(file)).toBe(false);
    await bench.save();
    expect(bench.close(file)).toBe(true);
});

it('preserves edits made while saving', async () => {
    const bench = create();
    const file = bench.files[0];
    file.value = 'first';
    const saved = bench.save();
    file.value = 'second';
    await saved;
    expect(bench.dirty(file)).toBe(true);
    file.value = 'first';
    expect(bench.dirty(file)).toBe(false);
});

it('reports failures without losing changes', async () => {
    const bench = create(() => {
        throw Error('offline');
    });
    bench.files[0].value = 'unsaved';
    await bench.save();
    expect(bench.output[0]).toContain('offline');
    expect(bench.dirty(bench.files[0])).toBe(true);
});
