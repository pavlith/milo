import { expect, it, vi } from 'vitest';
import { WorkbenchState } from '../src/lib/workbench/state.svelte';
import { LayoutPersistence } from '../src/lib/layout/persistence';
import { findLayoutNode } from '../src/lib/layout/model';
import { panePercentages } from '../src/lib/layout/sizing';

const create = () => new WorkbenchState({ name: 'Test', files: [] });
it('restores measured shell sizes, view selections, collapse and panel presentation without replacing documents', async () => {
    const bench = create();
    const group = bench.current;
    bench.layout.captureSizes('workbench', ['primary-sidebar', 'main'], [35, 65], 600);
    bench.view = 'Search';
    bench.auxiliary = 'Settings';
    bench.showPanel('Problems');
    bench.maximized = true;
    bench.direction = 'vertical';
    bench.layout.collapse('primary-sidebar');
    const snapshot = bench.layout.snapshot();
    let saved: unknown;
    const restored = new WorkbenchState({
        name: 'Restored',
        files: [],
        layoutStorage: {
            initial: snapshot,
            save: (value) => {
                saved = value;
            },
        },
    });
    expect(restored.layout.snapshot()).toEqual(snapshot);
    expect(restored.view).toBeNull();
    restored.layout.expand('primary-sidebar');
    expect(restored.view).toBe('Search');
    restored.panel = false;
    expect(restored.maximized).toBe(false);
    await restored.layout.flush();
    expect(saved).toEqual(restored.layout.snapshot());
    expect(bench.current).toBe(group);
    expect(bench.layout.restore({ ...snapshot, version: 2 })).toBe(false);
    expect(bench.layout.snapshot()).toEqual(snapshot);
    restored.disposeRegistrations();
    bench.disposeRegistrations();
});
it('rejects unfamiliar shell topology before persisting and keeps invalid measurements out of the model', () => {
    const bench = create();
    const before = bench.layout.snapshot();
    const save = vi.fn();
    const invalid = structuredClone(before);
    invalid.shell.root.id = 'foreign-shell';
    expect(
        () => new WorkbenchState({ name: 'Bad', files: [], layoutStorage: { initial: invalid, save } })
    ).toThrow('Invalid stored layout');
    expect(save).not.toHaveBeenCalled();
    bench.layout.captureSizes('workbench', ['main', 'primary-sidebar'], [40, 60], 600);
    bench.layout.captureSizes('workbench', ['primary-sidebar', 'main'], [NaN, 60], 600);
    expect(bench.layout.snapshot()).toEqual(before);
    bench.disposeRegistrations();
});
it('serializes host writes and coalesces intermediate snapshots', async () => {
    const bench = create();
    const initial = bench.layout.snapshot();
    let finish!: () => void;
    const writes: string[] = [];
    const persistence = new LayoutPersistence(
        {
            save: async (value) => {
                writes.push(value.primaryView);
                if (writes.length === 1) await new Promise<void>((resolve) => (finish = resolve));
            },
        },
        initial,
        vi.fn()
    );
    persistence.request({ ...initial, primaryView: 'First' });
    const flushed = persistence.flush();
    persistence.request({ ...initial, primaryView: 'Intermediate' });
    persistence.request({ ...initial, primaryView: 'Latest' });
    finish();
    expect(await flushed).toBe(true);
    expect(writes).toEqual(['First', 'Latest']);
    persistence.dispose();
    bench.disposeRegistrations();
});
it('retains failed snapshots for retry and aborts in-flight writes on disposal', async () => {
    const bench = create();
    const initial = bench.layout.snapshot();
    const report = vi.fn();
    const save = vi.fn().mockRejectedValueOnce(Error('offline')).mockResolvedValue(undefined);
    const persistence = new LayoutPersistence({ save }, initial, report);
    persistence.request({ ...initial, primaryView: 'Search' });
    expect(await persistence.flush()).toBe(false);
    expect(report).toHaveBeenCalledTimes(1);
    expect(await persistence.flush()).toBe(true);
    let finish!: () => void;
    let signal!: AbortSignal;
    save.mockImplementation((_value, nextSignal) => {
        signal = nextSignal;
        return new Promise<void>((resolve) => (finish = resolve));
    });
    persistence.request({ ...initial, primaryView: 'Latest' });
    const pending = persistence.flush();
    persistence.dispose();
    expect(signal.aborted).toBe(true);
    finish();
    expect(await pending).toBe(false);
    expect(report).toHaveBeenCalledTimes(1);
    bench.disposeRegistrations();
});
it('resolves mixed pane units against measured extent', () => {
    const bench = create();
    const snapshot = bench.layout.shellSnapshot();
    const root = snapshot.root;
    if (root.kind !== 'split') throw Error('Expected split');
    findLayoutNode(root, 'primary-sidebar')!.size = { unit: 'px', value: 120 };
    findLayoutNode(root, 'secondary-sidebar')!.size = { unit: 'percent', value: 20 };
    const sizes = panePercentages(root.children, 600);
    sizes.forEach((value, index) => expect(value).toBeCloseTo([20, 60, 20][index]));
    findLayoutNode(root, 'primary-sidebar')!.size = { unit: 'px', value: Number.MAX_VALUE };
    expect(panePercentages(root.children, 600).every((value) => Number.isFinite(value))).toBe(true);
    bench.disposeRegistrations();
});
