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
