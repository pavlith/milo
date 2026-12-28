import { describe, expect, it } from 'vitest';
import { createWorkbenchLayout } from '../src/lib/layout/operations';
import { findLayoutNode } from '../src/lib/layout/model';
import type { LayoutSplit } from '../src/lib/layout/model';
import { editorRegionId, paneOptions, projectWorkbenchLayout } from '../src/lib/layout/projection';

describe('Workbench render projection', () => {
    it('projects visible shell regions and the existing editor group IDs', () => {
        const snapshot = createWorkbenchLayout();
        const original = JSON.stringify(snapshot);
        const root = projectWorkbenchLayout(snapshot, [7, 12], 'vertical', false) as LayoutSplit;
        expect(root.children.map((node) => node.id)).toEqual([
            'primary-sidebar',
            'main',
            'secondary-sidebar',
        ]);
        const editor = findLayoutNode(root, 'editor') as LayoutSplit;
        expect(editor.direction).toBe('vertical');
        expect(editor.children.map((node) => node.id)).toEqual([editorRegionId(7), editorRegionId(12)]);
        expect(findLayoutNode(root, 'bottom-panel')?.size).toEqual({ unit: 'percent', value: 0 });
        expect(JSON.stringify(snapshot)).toBe(original);
    });

    it('keeps the editor group IDs after toggling panel maximization', () => {
        const snapshot = createWorkbenchLayout();
        findLayoutNode(snapshot.root, 'bottom-panel')!.hidden = false;
        const before = JSON.stringify(snapshot);
        const maximized = projectWorkbenchLayout(snapshot, [7], 'horizontal', true)!;
        expect(findLayoutNode(maximized, 'editor')?.size).toEqual({ unit: 'percent', value: 0 });
        const main = findLayoutNode(maximized, 'main') as LayoutSplit;
        expect(main.children.map((node) => node.id)).toEqual(['editor', 'bottom-panel']);
        expect(paneOptions(main.children[0], false)).toEqual({ defaultSize: 0, minSize: 0, maxSize: 0 });
        const restored = projectWorkbenchLayout(snapshot, [7], 'horizontal', false)!;
        expect(findLayoutNode(restored, editorRegionId(7))).toBeDefined();
        expect(JSON.stringify(snapshot)).toBe(before);
    });

    it('retains pane constraints and mounted collapsed regions', () => {
        const snapshot = createWorkbenchLayout();
        const sidebar = findLayoutNode(snapshot.root, 'primary-sidebar')!;
        expect(paneOptions(sidebar, false)).toEqual({
            defaultSize: 20,
            minSize: 12,
            maxSize: 36,
            collapsible: true,
            collapsedSize: 0,
        });
        sidebar.size = { unit: 'collapsed', restore: { unit: 'percent', value: 22 } };
        const root = projectWorkbenchLayout(snapshot, [1], 'horizontal', false)!;
        expect(findLayoutNode(root, 'primary-sidebar')?.size).toEqual({ unit: 'percent', value: 0 });
        expect(findLayoutNode(root, editorRegionId(1))).toBeDefined();
    });
});
