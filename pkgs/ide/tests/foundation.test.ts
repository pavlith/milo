import { describe, expect, it } from 'vitest';
import { QuickAccess } from '../src/lib/monaco/quick-access.svelte';
import { Search } from '../src/lib/search/state.svelte';
import { WorkbenchState } from '../src/lib/workbench/state.svelte';

const provider = (label: string) => ({
    prefix: '>',
    label,
    items: () => [],
});

describe('Quick Access lifecycle', () => {
    it('disposes the provider and closes its active picker', () => {
        const access = new QuickAccess();
        const registration = access.register(provider('Commands'));
        expect(access.show('>')).toBe(true);
        registration.dispose();
        expect(access.active).toBeUndefined();
        expect(access.show('>')).toBe(false);
    });

    it('does not remove a replacement provider when disposing an older registration', () => {
        const access = new QuickAccess();
        const registration = access.register(provider('Old'));
        const next = provider('New');
        access.register(next);
        access.show('>');
        registration.dispose();
        expect(access.active).toBe(next);
        expect(access.show('>')).toBe(true);
    });

    it('clears providers and pending dialogs when the workbench is disposed', async () => {
        const bench = new WorkbenchState({ name: 'Test', files: [] });
        bench.quickAccess.register(provider('Commands'));
        bench.quickAccess.show('>query');
        const first = bench.dialogs.confirm('First');
        const second = bench.dialogs.prompt('Second');
        bench.disposeRegistrations();
        bench.disposeRegistrations();
        expect(bench.quickAccess.active).toBeUndefined();
        expect(bench.quickAccess.query).toBe('');
        expect(bench.quickAccess.show('>')).toBe(false);
        expect(await first).toBe(false);
        expect(await second).toBeNull();
    });
});

describe('Workspace search', () => {
    it('returns every match and reuses correct results after edits', () => {
        const search = new Search();
        const file = { path: 'a', value: 'foo foo\nfoo' };
        search.query = 'foo';
        expect(search.find([file]).map(({ line, column }) => [line, column]))
            .toEqual([[1, 1], [1, 5], [2, 1]]);
        file.value = 'x foo';
        expect(search.find([file]).map(({ column }) => column)).toEqual([3]);
    });

    it('terminates for zero-width regular expressions', () => {
        const search = new Search();
        search.regex = true;
        search.query = '(?=a)';
        expect(search.find([{ path: 'a', value: 'aa' }]).map(({ column }) => column))
            .toEqual([1, 2]);
    });

    it('expands regex capture groups and preserves literal replacement in plain search', () => {
        const search = new Search();
        const file = { path: 'a', value: 'foo1 foo2' };
        search.regex = true;
        search.query = 'foo(\\d)';
        search.replacement = 'bar$1';
        search.replace([file]);
        expect(file.value).toBe('bar1 bar2');
        search.regex = false;
        search.query = 'bar';
        search.replacement = '$&';
        search.replace([file]);
        expect(file.value).toBe('$&1 $&2');
    });
});
