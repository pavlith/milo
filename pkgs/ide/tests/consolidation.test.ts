import { describe, expect, it } from 'vitest';
import { WorkbenchState } from '../src/lib/workbench/state.svelte';
import { serializeEditorWorkspace } from '../src/runtime/editors/persistence';

const create = () =>
    new WorkbenchState({
        name: 'Test',
        files: [
            { path: 'a', value: 'A' },
            { path: 'b', value: 'B' },
        ],
    });

describe('file host on the universal runtime', () => {
    it('projects universal selection and retains session view state through moves and restoration', () => {
        const bench = create();
        const file = bench.active!;
        const tab = bench.editorState.tab(file)!;
        const session = bench.runtime.manager.context(tab.id);
        expect(session.setViewState({ cursor: 15, scrollTop: 200 })).toBe(true);
        bench.runtime.manager.split('vertical');
        expect(bench.groups).toHaveLength(2);
        const second = bench.current;
        expect(second.active).toBe(file);
        bench.runtime.manager.focusTab(tab.id);
        expect(bench.current.id).toBe(tab.groupId);
        bench.moveTab(file, bench.current, second, 0);
        // Destination already has this resource; it remains a single file tab.
        expect(bench.tabs).toEqual([file]);
        expect(bench.groups).toHaveLength(1);
        const snapshot = bench.layout.snapshot();
        const restored = new WorkbenchState({
            name: 'Restored',
            files: [{ path: 'a', value: 'A' }],
            layoutStorage: { initial: snapshot },
        });
        expect(restored.active?.path).toBe('a');
        expect(restored.current.id).toBe(second.id);
        restored.disposeRegistrations();
        bench.disposeRegistrations();
    });

    it('persists validated view state and refuses to restore over dirty runtime editors', () => {
        const bench = create();
        const tab = bench.editorState.tab(bench.active!)!;
        const context = bench.runtime.manager.context(tab.id);
        expect(context.setViewState({ scrollTop: 120, cursor: { line: 8 } })).toBe(true);
        expect(context.setViewState({ value: 'x'.repeat(65537) })).toBe(false);
        const cyclic: Record<string, unknown> = {};
        cyclic.self = cyclic;
        expect(context.setViewState(cyclic)).toBe(false);
        const snapshot = serializeEditorWorkspace(bench.runtime.manager.state, bench.runtime.registry);
        const restored = new WorkbenchState({ name: 'Restored', files: [{ path: 'a', value: 'A' }] });
        expect(restored.runtime.manager.restore(snapshot)).toBe(true);
        const restoredTab = restored.runtime.manager.focusedGroup.tabs[0];
        expect(restored.runtime.manager.context(restoredTab.id).viewState).toEqual({
            scrollTop: 120,
            cursor: { line: 8 },
        });
        restored.runtime.manager.setResourceDirty(restoredTab, true);
        expect(restored.runtime.manager.restore(snapshot)).toBe(false);
        expect(restored.runtime.manager.focusedGroup.tabs[0].dirty).toBe(true);
        bench.disposeRegistrations();
        restored.disposeRegistrations();
    });

    it('renames resources without losing tab identity or view state', async () => {
        const bench = create();
        const tab = bench.editorState.tab(bench.active!)!;
        bench.runtime.manager.context(tab.id).setViewState({ scrollTop: 22 });
        expect(await bench.change('rename', 'a', false, 'renamed')).toBe(true);
        const renamed = bench.runtime.manager.focusedGroup.tabs[0];
        expect(renamed.id).toBe(tab.id);
        expect(renamed.resource).toBe('file:renamed');
        expect(renamed.title).toBe('renamed');
        expect(renamed.viewState).toEqual({ scrollTop: 22 });
        bench.disposeRegistrations();
    });

    it('executes extension commands through the shared action owner and removes them on unload', async () => {
        const bench = create();
        let count = 0;
        const command = {
            id: 'test.command',
            title: 'Test',
            menu: false as const,
            run: () => {
                count++;
                return 'result';
            },
        };
        bench.extensions.load({ id: 'test.extension', commands: [command] }, bench);
        expect(bench.commands.items.some((item) => item.id === command.id)).toBe(true);
        expect(bench.api.runtime).toBe(bench.runtime);
        expect('menuBar' in bench.api).toBe(false);
        const action = bench.runtime.actions.list()[0];
        expect(action.owner).toMatch(/^ide.extension\./);
        expect(await bench.commands.executeCommand(command.id)).toBe('result');
        expect(count).toBe(1);
        bench.extensions.unload('test.extension');
        expect(bench.runtime.actions.lookup(action.id)).toBeUndefined();
        await bench.commands.run(command);
        expect(count).toBe(1);
        bench.disposeRegistrations();
    });

    it('projects canonical actions into the palette and rejects stale replaced registrations', async () => {
        const bench = create();
        let count = 0;
        const release = bench.runtime.actions.register({
            id: 'test.external',
            owner: 'test',
            title: { en: 'External', ru: 'Внешняя' },
            run: () => {
                count++;
            },
        });
        const item = bench.commands.items.find((item) => item.id === 'test.external')!;
        expect(item.title).toBe('External');
        bench.palette = true;
        await bench.commands.run(item);
        expect(count).toBe(1);
        expect(bench.palette).toBe(false);
        bench.prefs.locale = 'ru';
        expect(bench.commands.items.find((item) => item.id === 'test.external')?.title).toBe('Внешняя');
        release();
        bench.runtime.actions.register({
            id: 'test.external',
            owner: 'test',
            title: 'Replaced',
            run: () => {
                count++;
            },
        });
        await bench.commands.run(item);
        expect(count).toBe(1);
        await bench.disposeRegistrations();
    });

    it('projects editor, split and overlay context through the canonical action registry', async () => {
        const bench = create();
        expect(bench.runtime.actions.context().flags).toEqual(['workbench', 'group', 'editor']);
        bench.runtime.manager.split('vertical');
        expect(bench.runtime.actions.context().flags).toContain('multiple-groups');
        bench.palette = true;
        expect(bench.runtime.actions.context().layer).toBe('command');
        const confirmation = bench.dialogs.confirm('Continue?');
        expect(bench.runtime.actions.context().layer).toBe('modal');
        bench.dialogs.finish(null);
        await confirmation;
        expect(bench.runtime.actions.context().layer).toBe('command');
        await bench.disposeRegistrations();
    });

    it('keeps focus and Zen modes transient and preserves sessions when applying presets', () => {
        const bench = create();
        const tab = bench.runtime.manager.focusedGroup.tabs[0];
        const session = bench.runtime.manager.context(tab.id);
        const before = bench.layout.snapshot();
        bench.layout.toggleFocusMode();
        expect(bench.layout.mode).toBe('focus');
        expect(bench.layout.snapshot()).toEqual(before);
        bench.layout.toggleZenMode();
        expect(bench.layout.mode).toBe('zen');
        bench.layout.applyPreset('data');
        expect(bench.layout.mode).toBe('normal');
        expect(bench.panel).toBe(true);
        expect(bench.runtime.manager.context(tab.id)).toBe(session);
        bench.disposeRegistrations();
    });
});
