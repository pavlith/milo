import { describe, expect, it } from 'vitest';
import { WorkbenchState } from '../src/lib/workbench/state.svelte';
import { LayoutRuntime } from '../src/lib/layout/runtime.svelte';
import { projectWorkbenchLayout } from '../src/lib/layout/projection';
import { findLayoutNode } from '../src/lib/layout/model';
import { AppearanceRuntime } from '../src/lib/settings/appearance.svelte';
import { ActionRegistry } from '../src/runtime/actions/registry';
import { resolveShortcut } from '../src/runtime/actions/shortcuts';
import { createWorkbenchRuntime } from '../src/runtime/shared/runtime';
import { writeEditorDrag, readEditorDrag } from '../src/runtime/editors/drag';

const context = () => ({ layer: 'workbench' as const, flags: ['workbench' as const] });
const key = (key: string) =>
    ({
        key,
        code: 'Key' + key.toUpperCase(),
        ctrlKey: true,
        shiftKey: false,
        altKey: false,
        metaKey: false,
        preventDefault() {},
        stopPropagation() {},
    }) as KeyboardEvent;

describe('universal Workbench contracts', () => {
    it('keeps shell geometry and mounted identities across modes, presets and sidebar hiding', () => {
        const layout = new LayoutRuntime();
        layout.resize('primary-sidebar', { unit: 'percent', value: 31 });
        layout.show('bottom-panel');
        const before = layout.snapshot();
        layout.toggleFocusMode();
        const projected = projectWorkbenchLayout(layout.renderSnapshot(), [], 'horizontal', false)!;
        expect(findLayoutNode(projected, 'primary-sidebar')?.size).toEqual({
            unit: 'percent',
            value: 0,
        });
        expect(findLayoutNode(projected, 'bottom-panel')).toBeDefined();
        expect(findLayoutNode(projected, 'editor')).toBeDefined();
        expect(layout.snapshot()).toEqual(before);
        layout.toggleFocusMode();
        expect(layout.snapshot()).toEqual(before);
        layout.applyPreset('minimal');
        expect(layout.isVisible('primary-sidebar')).toBe(false);
        layout.applyPreset('data');
        expect(layout.isVisible('secondary-sidebar')).toBe(true);
        expect(layout.isVisible('bottom-panel')).toBe(true);
        layout.toggleZenMode();
        expect(layout.mode).toBe('zen');
        layout.reset();
        expect(layout.mode).toBe('normal');
    });

    it('isolates appearance, bounds CSS preferences and retains validated custom theme imports', async () => {
        const first = new AppearanceRuntime();
        const second = new AppearanceRuntime();
        first.prefs.update({ fontFamily: 'red;position:fixed', radius: 99, uiFontSize: 1 });
        expect(first.variables).not.toContain('position');
        expect(first.prefs.radius).toBe(16);
        expect(first.prefs.uiFontSize).toBe(10);
        const theme = await first.userThemes.import(
            JSON.stringify({ name: 'Local', type: 'light', colors: { 'editor.background': '#ffffff' } })
        );
        first.prefs.theme = theme.id;
        expect(first.themes.getColorThemeMode()).toBe('light');
        expect(second.themes.getThemeById(theme.id)).toBeUndefined();
        await expect(
            first.userThemes.import(JSON.stringify({ name: 'Unsafe', include: 'remote.json' }))
        ).rejects.toThrow();
        first.dispose();
        second.dispose();
    });

    it('resolves chords and user overrides in one registry, rechecking disposed owners', () => {
        const actions = new ActionRegistry(context, () => {});
        const remove = actions.register({
            id: 'test.chord',
            owner: 'test',
            title: 'Chord',
            binding: { key: 'k', chord: 'Ctrl+C' },
            run() {},
        });
        expect(resolveShortcut(actions, key('k'), context(), false, false)).toBeUndefined();
        expect(resolveShortcut(actions, key('c'), context(), false, false)).toBe('test.chord');
        actions.shortcuts.set('test.chord', 'Ctrl+X');
        expect(resolveShortcut(actions, key('x'), context(), false, false)).toBe('test.chord');
        remove();
        expect(resolveShortcut(actions, key('x'), context(), false, false)).toBeUndefined();
    });

    it('preserves modifiers when resolving physical keys on a Russian layout', () => {
        const actions = new ActionRegistry(context, () => {});
        actions.register({ id: 'test.physical', owner: 'test', title: 'Physical', binding: { key: 'r', code: 'KeyR' }, run() {} });
        expect(resolveShortcut(actions, { ...key('r'), key: 'к' } as KeyboardEvent, context(), false, false)).toBe('test.physical');
    });

    it('projects text-host overrides into canonical dispatch without retaining the old shortcut', async () => {
        const bench = new WorkbenchState({ name: 'Keys', files: [] });
        bench.commands.syncDefaults(bench.commands.builtinCommands);
        const actions = bench.runtime.actions;
        const before = actions.list().map(action => action.id);
        bench.commands.syncDefaults(bench.commands.builtinCommands);
        expect(actions.list().map(action => action.id)).toEqual(before);
        bench.commands.keybindings.set('save', 'Ctrl+Alt+S');
        expect(resolveShortcut(actions, key('s'), context(), false, true)).toBeUndefined();
        expect(resolveShortcut(actions, { ...key('s'), altKey: true } as KeyboardEvent, context(), false, true)).toBeTruthy();
        await bench.disposeRegistrations();
    });

    it('rejects cross-instance and stale editor drag payloads even with matching restored IDs', async () => {
        const first = createWorkbenchRuntime({ context, report() {} });
        const second = createWorkbenchRuntime({ context, report() {} });
        for (const runtime of [first, second]) {
            runtime.registry.register({
                id: 'test.text',
                ownerId: 'test',
                kind: 'resource',
                title: 'Text',
                describe: (resource) => ({ title: resource }),
                canRestore: () => true,
                load: async () => ({ default: (() => {}) as never }),
            });
            runtime.manager.open({ editorTypeId: 'test.text', resource: 'same' });
        }
        const data = new Map<string, string>();
        const event = {
            dataTransfer: {
                setData: (key: string, value: string) => data.set(key, value),
                getData: (key: string) => data.get(key),
            },
        } as unknown as DragEvent;
        const tab = first.manager.focusedGroup.tabs[0];
        expect(
            second.manager.restore({
                groups: [{ id: tab.groupId, activeId: tab.id, tabs: [{ ...tab }] }],
                focusedGroupId: tab.groupId,
            })
        ).toBe(true);
        expect(second.manager.focusedGroup.tabs[0].id).toBe(tab.id);
        writeEditorDrag(event, first.manager, tab.id);
        expect(readEditorDrag(event, first.manager)).toBe(tab.id);
        expect(readEditorDrag(event, second.manager)).toBeUndefined();
        await first.manager.close(first.manager.focusedGroup.id, 'all');
        expect(readEditorDrag(event, first.manager)).toBeUndefined();
        await first.lifetime.dispose();
        await second.lifetime.dispose();
    });
});
