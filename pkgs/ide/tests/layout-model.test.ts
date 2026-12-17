import { describe, expect, it } from 'vitest';
import { findLayoutNode, parseLayoutSnapshot } from '../src/lib/layout/model';
import type { LayoutDirection, LayoutNode, LayoutRegion, LayoutSize, LayoutSnapshot, LayoutSplit } from '../src/lib/layout/model';

const region = (id: string, hidden = false, size: LayoutSize = { unit: 'flex', value: 1 }): LayoutRegion =>
    ({ kind: 'region', id, size, hidden });
const split = (id: string, children: LayoutNode[], direction: LayoutDirection = 'horizontal'): LayoutSplit =>
    ({ kind: 'split', id, size: { unit: 'flex', value: 1 }, hidden: false, direction, children });

function fixture(): LayoutSnapshot {
    return {
        version: 1,
        root: split('root', [
            region('sidebar', false, { unit: 'px', value: 240 }),
            split('main', [
                region('editor'),
                region('panel', false, { unit: 'collapsed', restore: { unit: 'percent', value: 25 } }),
            ], 'vertical'),
        ]),
        activeRegion: 'editor',
    };
}

describe('layout snapshot model', () => {
    it('round-trips nested splits and returns independent canonical data', () => {
        const original = fixture();
        const restored = parseLayoutSnapshot(JSON.parse(JSON.stringify(original)));
        expect(restored).toEqual(original);
        expect(restored?.root).not.toBe(original.root);
        expect(parseLayoutSnapshot(original)?.root).not.toBe(original.root);
    });

    it('retains the expanded size of a collapsed region', () => {
        const restored = parseLayoutSnapshot(fixture())!;
        expect(findLayoutNode(restored.root, 'panel')?.size).toEqual({
            unit: 'collapsed', restore: { unit: 'percent', value: 25 },
        });
        expect(findLayoutNode(restored.root, 'missing')).toBeUndefined();
    });

    it('rejects invalid versions and unavailable active regions', () => {
        const snapshot = fixture();
        for (const value of [
            { ...snapshot, version: 2 },
            { ...snapshot, activeRegion: 'panel' },
            { ...snapshot, activeRegion: 'main' },
            { ...snapshot, activeRegion: 'missing' },
        ]) expect(parseLayoutSnapshot(value)).toBeNull();
    });

    it('rejects duplicate IDs, empty splits, hidden roots, and invalid sizes', () => {
        for (const root of [
            split('root', [region('a'), region('a')]),
            split('root', [region('a')]),
            region('a', true),
            region('a', false, { unit: 'percent', value: 101 }),
            region('a', false, { unit: 'px', value: Infinity }),
            region('a', false, { unit: 'flex', value: 0 }),
        ]) expect(parseLayoutSnapshot({ version: 1, root })).toBeNull();
    });

    it('bounds recursive input', () => {
        let root: LayoutNode = region('leaf');
        for (let i = 0; i < 34; i++) root = split('s' + i, [region('r' + i), root]);
        expect(parseLayoutSnapshot({ version: 1, root })).toBeNull();
    });
});
