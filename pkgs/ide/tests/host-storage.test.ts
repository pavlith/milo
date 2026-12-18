import { describe, expect, it } from 'vitest';
import { browserWorkspace } from '../src/lib/provider/browser-workspace';
import { createMemoryStorage } from '../src/runtime/model/platform';
import { WorkbenchState } from '../src/lib/workbench/state.svelte';

describe('host storage adapters', () => {
    it('isolates ephemeral shells and browser namespaces', async () => {
        const first = new WorkbenchState({ name: 'First', files: [] });
        const second = new WorkbenchState({ name: 'Second', files: [] });
        first.preferences.setItem('key', 'first');
        expect(second.preferences.getItem('key')).toBeNull();
        const storage = createMemoryStorage();
        const one = browserWorkspace(storage, 'one');
        one.change!({ kind: 'create', path: 'a', folder: false, value: 'A' });
        expect(browserWorkspace(storage, 'one').files[0].value).toBe('A');
        expect(browserWorkspace(storage, 'two').files).toEqual([]);
        await first.disposeRegistrations();
        await second.disposeRegistrations();
    });

    it('does not save unsaved edits as a side effect of structural changes', () => {
        const storage = createMemoryStorage();
        const host = browserWorkspace(storage, 'test');
        const file = { path: 'a', value: 'saved' };
        host.save!(file);
        file.value = 'unsaved';
        host.change!({ kind: 'create', path: 'folder', folder: true });
        expect(browserWorkspace(storage, 'test').files[0].value).toBe('saved');
        const restored = browserWorkspace(storage, 'test');
        restored.files[0].value = 'another unsaved edit';
        restored.change!({ kind: 'create', path: 'other', folder: true });
        expect(browserWorkspace(storage, 'test').files[0].value).toBe('saved');
    });

    it('preserves the saved baseline after rejected writes', () => {
        const storage = createMemoryStorage();
        let reject = false;
        const host = browserWorkspace({ ...storage, setItem(key, value) {
            if (reject) throw Error('Storage unavailable');
            storage.setItem(key, value);
        } }, 'test');
        host.save!({ path: 'a', value: 'saved' });
        reject = true;
        expect(() => host.save!({ path: 'a', value: 'rejected' })).toThrow();
        reject = false;
        host.change!({ kind: 'create', path: 'folder', folder: true });
        expect(browserWorkspace(storage, 'test').files[0].value).toBe('saved');
    });

    it('fails before writing malformed or incompatible workspace records', () => {
        const storage = createMemoryStorage();
        for (const value of ['{', '{"files":null,"folders":[]}', '{"files":[{"path":"a"}],"folders":[]}']) {
            storage.setItem('test', value);
            expect(() => browserWorkspace(storage, 'test')).toThrow();
            expect(storage.getItem('test')).toBe(value);
        }
    });
});
