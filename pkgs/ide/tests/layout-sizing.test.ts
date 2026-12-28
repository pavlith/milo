import { expect, it } from 'vitest';
import { resolvePaneSizes } from '../src/lib/workbench/layout.svelte';

it('resolves pixels against the actual nested group extent', () => {
    expect(resolvePaneSizes([200, 'auto'], 500)).toEqual([40, 60]);
    expect(resolvePaneSizes(['200px', 'auto'], 1000)).toEqual([20, 80]);
});
it('keeps percentages independent of window dimensions', () => {
    expect(resolvePaneSizes(['25%', '75%'], 0)).toEqual([25, 75]);
});
it('distributes flexible panes and rejects malformed sizes', () => {
    expect(resolvePaneSizes(['20%', 'auto', 'auto'], 500)).toEqual([20, 40, 40]);
    for (const size of [-1, NaN, Infinity, '20garbage', '0px']) {
        expect(() => resolvePaneSizes([size], 500)).toThrow();
    }
    expect(() => resolvePaneSizes([200, 'auto'], 0)).toThrow();
});

it('public resize adapters update durable geometry without a mounted PaneForge group', async () => {
    const { WorkbenchState } = await import('../src/lib/workbench/state.svelte');
    const first = new WorkbenchState({ name: 'First', files: [] });
    const second = new WorkbenchState({ name: 'Second', files: [] });
    const other = second.layout.snapshot();
    first.layout.setPaneSize(['30%', '70%', '0%']);
    const sizes = first.layout.getState().splitPanePos.map(Number.parseFloat);
    expect(sizes[0]).toBeCloseTo(30);
    expect(sizes[1]).toBeCloseTo(70);
    first.panel = true;
    first.layout.setHorizontalPaneSize(['65%', '35%']);
    const normal = first.layout.snapshot();
    first.maximized = true;
    first.layout.setHorizontalPaneSize(['0%', '100%']);
    expect(first.layout.snapshot().shell).toEqual(normal.shell);
    expect(second.layout.snapshot()).toEqual(other);
    const restored = new WorkbenchState({
        name: 'Restored',
        files: [],
        layoutStorage: { initial: first.layout.snapshot() },
    });
    expect(restored.maximized).toBe(true);
    expect(restored.layout.snapshot()).toEqual(first.layout.snapshot());
    restored.panel = false;
    expect(restored.maximized).toBe(false);
    await Promise.all([
        first.disposeRegistrations(),
        second.disposeRegistrations(),
        restored.disposeRegistrations(),
    ]);
});

it('resizes the actual nested editor root and changes direction through EditorManager', async () => {
    const { WorkbenchState } = await import('../src/lib/workbench/state.svelte');
    const bench = new WorkbenchState({ name: 'Nested', files: [{ path: 'a', value: 'A' }] });
    bench.runtime.manager.split('horizontal');
    bench.runtime.manager.split('vertical');
    bench.layout.setGroupSplitSize(['35%', '65%']);
    const root = bench.runtime.manager.layout.root;
    expect(root.kind).toBe('split');
    if (root.kind === 'split') {
        expect(root.children.map((child) => child.size)).toEqual([
            { unit: 'percent', value: 35 },
            { unit: 'percent', value: 65 },
        ]);
        expect(root.children[1].kind).toBe('split');
    }
    bench.layout.setEditorGroupDirection('vertical');
    const changed = bench.runtime.manager.layout.root;
    expect(changed.kind === 'split' && changed.direction).toBe('vertical');
    const restored = new WorkbenchState({
        name: 'Restored',
        files: [{ path: 'a', value: 'A' }],
        layoutStorage: { initial: bench.layout.snapshot() },
    });
    expect(restored.runtime.manager.layout).toEqual(bench.runtime.manager.layout);
    bench.layout.reset();
    expect(bench.layout.mode).toBe('normal');
    expect(bench.maximized).toBe(false);
    expect(bench.groups).toHaveLength(3);
    await Promise.all([bench.disposeRegistrations(), restored.disposeRegistrations()]);
});


it('flush does not persist transient mounted pane sizes in Focus or Zen mode', async () => {
    const { WorkbenchState } = await import('../src/lib/workbench/state.svelte');
    const bench = new WorkbenchState({ name: 'Modes', files: [] });
    bench.layout.setPaneSize(['30%', '70%', '0%']);
    const before = bench.layout.snapshot();
    bench.layout.outer = { getLayout: () => [0, 100, 0] } as NonNullable<typeof bench.layout.outer>;
    bench.layout.outerElement = { clientWidth: 1000 } as HTMLElement;
    for (const mode of ['focus', 'zen'] as const) {
        bench.layout.mode = mode;
        bench.layout.captureSizes('workbench', ['primary-sidebar', 'main', 'secondary-sidebar'], [0, 100, 0], 1000);
        expect(await bench.layout.flush()).toBe(true);
        expect(bench.layout.snapshot()).toEqual(before);
    }
    await bench.disposeRegistrations();
});
