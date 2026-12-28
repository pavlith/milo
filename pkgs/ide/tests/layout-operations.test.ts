import { describe, expect, it } from 'vitest';
import { findLayoutNode } from '../src/lib/layout/model';
import { LayoutRuntime } from '../src/lib/layout/runtime.svelte';
import { createWorkbenchLayout } from '../src/lib/layout/operations';

describe('logical layout operations', () => {
    it('preserves expanded size and keeps collapse independent of visibility', () => {
        const runtime = new LayoutRuntime();
        expect(runtime.collapse('primary-sidebar')).toBe(true);
        expect(runtime.isHidden('primary-sidebar')).toBe(false);
        expect(findLayoutNode(runtime.snapshot().root, 'primary-sidebar')?.size).toEqual({
            unit: 'collapsed',
            restore: { unit: 'percent', value: 20 },
        });
        expect(runtime.resize('primary-sidebar', { unit: 'px', value: 240 })).toBe(true);
        expect(runtime.expand('primary-sidebar')).toBe(true);
        expect(findLayoutNode(runtime.snapshot().root, 'primary-sidebar')?.size).toEqual({
            unit: 'px',
            value: 240,
        });
    });

    it('rejects invalid sizes and collapsing the last available region atomically', () => {
        const runtime = new LayoutRuntime();
        runtime.hide('primary-sidebar');
        const before = runtime.snapshot();
        expect(runtime.collapse('editor')).toBe(false);
        expect(runtime.resize('editor', { unit: 'percent', value: 101 })).toBe(false);
        expect(runtime.resize('editor', { unit: 'px', value: Infinity })).toBe(false);
        expect(runtime.resize('workbench', { unit: 'flex', value: 2 })).toBe(false);
        expect(runtime.snapshot()).toEqual(before);
    });

    it('focuses visible leaves only and clears focus on collapse', () => {
        const runtime = new LayoutRuntime();
        expect(runtime.focus('bottom-panel')).toBe(false);
        expect(runtime.focus('main')).toBe(false);
        expect(runtime.focus('primary-sidebar')).toBe(true);
        expect(runtime.collapse('primary-sidebar')).toBe(true);
        expect(runtime.snapshot().activeRegion).toBeUndefined();
        expect(runtime.focus('primary-sidebar')).toBe(false);
        expect(runtime.focus('editor')).toBe(true);
    });

    it('moves nodes across splits without changing their IDs or sizes', () => {
        const runtime = new LayoutRuntime();
        const sidebar = findLayoutNode(runtime.snapshot().root, 'primary-sidebar');
        expect(runtime.move('primary-sidebar', 'main', 1)).toBe(true);
        expect(runtime.childIds('workbench')).toEqual(['main', 'secondary-sidebar']);
        expect(runtime.childIds('main')).toEqual(['editor', 'primary-sidebar', 'bottom-panel']);
        expect(findLayoutNode(runtime.snapshot().root, 'primary-sidebar')).toEqual(sidebar);
    });

    it('rejects cycles, unary splits, invalid indices and root moves', () => {
        const runtime = new LayoutRuntime();
        const before = runtime.snapshot();
        expect(runtime.move('main', 'main', 0)).toBe(false);
        expect(runtime.move('editor', 'workbench', 0)).toBe(false);
        expect(runtime.move('workbench', 'main', 0)).toBe(false);
        expect(runtime.move('primary-sidebar', 'main', 3)).toBe(false);
        expect(runtime.move('primary-sidebar', 'main', -1)).toBe(false);
        expect(runtime.snapshot()).toEqual(before);
    });

    it('restores independent snapshots and resets to the instance initial state', () => {
        const initial = createWorkbenchLayout();
        const runtime = new LayoutRuntime(initial);
        runtime.show('bottom-panel');
        const saved = runtime.snapshot();
        runtime.toggle('bottom-panel');
        expect(runtime.restore(saved)).toBe(true);
        findLayoutNode(saved.root, 'bottom-panel')!.hidden = true;
        expect(runtime.isHidden('bottom-panel')).toBe(false);
        expect(runtime.restore({ version: 99 })).toBe(false);
        expect(runtime.isHidden('bottom-panel')).toBe(false);
        runtime.reset();
        expect(runtime.snapshot()).toEqual(initial);
    });
});
