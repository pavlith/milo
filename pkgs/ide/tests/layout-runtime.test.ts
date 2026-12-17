import { describe, expect, it } from 'vitest';
import { LayoutRuntime } from '../src/lib/layout/runtime.svelte';
import { findLayoutNode } from '../src/lib/layout/model';
import { createWorkbenchLayout } from '../src/lib/layout/operations';
import { WorkbenchState } from '../src/lib/workbench/state.svelte';

describe('layout runtime', () => {
    it('updates visibility without sharing state or exposing internal snapshots', () => {
        const first = new LayoutRuntime();
        const second = new LayoutRuntime();
        expect(first.setHidden('bottom-panel', false)).toBe(true);
        expect(first.isHidden('bottom-panel')).toBe(false);
        expect(second.isHidden('bottom-panel')).toBe(true);
        const snapshot = first.snapshot();
        findLayoutNode(snapshot.root, 'bottom-panel')!.hidden = true;
        expect(first.isHidden('bottom-panel')).toBe(false);
    });

    it('reorders only complete sibling permutations', () => {
        const runtime = new LayoutRuntime();
        const order = ['main', 'primary-sidebar', 'secondary-sidebar'];
        expect(runtime.reorder('workbench', order)).toBe(true);
        const snapshot = runtime.snapshot();
        expect(runtime.childIds('workbench')).toEqual(order);
        expect(runtime.reorder('workbench', ['main', 'main', 'secondary-sidebar'])).toBe(false);
        expect(runtime.reorder('workbench', ['main', 'primary-sidebar', 'unknown'])).toBe(false);
        expect(runtime.snapshot()).toEqual(snapshot);
    });

    it('rejects invalid visibility changes and clears obscured focus', () => {
        const runtime = new LayoutRuntime();
        const snapshot = runtime.snapshot();
        expect(runtime.setHidden('missing', false)).toBe(false);
        expect(runtime.setHidden('workbench', true)).toBe(false);
        expect(runtime.snapshot()).toEqual(snapshot);
        expect(runtime.setHidden('main', true)).toBe(true);
        expect(runtime.snapshot().activeRegion).toBeUndefined();
        expect(runtime.setHidden('primary-sidebar', true)).toBe(false);
    });

    it('copies the supplied initial state', () => {
        const initial = createWorkbenchLayout();
        const runtime = new LayoutRuntime(initial);
        findLayoutNode(initial.root, 'primary-sidebar')!.hidden = true;
        expect(runtime.isHidden('primary-sidebar')).toBe(false);
    });
});

describe('Workbench shell integration', () => {
    it('keeps existing view APIs and shell visibility in one logical state', () => {
        const bench = new WorkbenchState({ name: 'shell', files: [{ path: 'a.txt', value: 'draft' }] });
        const other = new WorkbenchState({ name: 'other', files: [] });
        try {
            const group = bench.current;
            const document = bench.active;
            bench.view = 'Search';
            bench.auxiliary = 'Settings';
            bench.showPanel('Problems');
            bench.layout.setSideBarPosition('right');
            expect(bench.view).toBe('Search');
            expect(bench.auxiliary).toBe('Settings');
            expect(bench.panel).toBe(true);
            expect(bench.layout.position).toBe('right');
            const snapshot = bench.layout.shellSnapshot();
            expect(findLayoutNode(snapshot.root, 'bottom-panel')?.hidden).toBe(false);
            expect(findLayoutNode(snapshot.root, 'secondary-sidebar')?.hidden).toBe(false);
            expect(other.layout.position).toBe('left');
            expect(other.panel).toBe(false);
            bench.layout.setSideBar(true);
            bench.layout.setAuxiliaryBar(true);
            bench.layout.setPanel(true);
            expect(bench.view).toBeNull();
            expect(bench.auxiliary).toBeNull();
            expect(bench.panel).toBe(false);
            bench.layout.reset();
            expect(bench.view).toBe('Explorer');
            expect(bench.layout.position).toBe('left');
            expect(bench.current).toBe(group);
            expect(bench.active).toBe(document);
        } finally {
            bench.disposeRegistrations();
            other.disposeRegistrations();
        }
    });
});
