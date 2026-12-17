import { describe, expect, it } from 'vitest';
import { WorkbenchState } from '../src/lib/workbench/state.svelte';
import { getThemeData } from '../src/lib/settings/theme-data';

describe('First-version runtime contracts', () => {
    it('uses the canonical API without controller or Molecule adapters', () => {
        const bench = new WorkbenchState({ name: 'Test', files: [] });
        expect(bench.api.event).toBe(bench.events);
        expect(bench.api.signal).toBe(bench.lifetime.signal);
        expect('controllers' in bench.api).toBe(false);
        expect('controllers' in bench).toBe(false);
        expect('molecule' in bench).toBe(false);
        bench.disposeRegistrations();
    });

    it('keeps event delivery scoped to the owning workbench', () => {
        const first = new WorkbenchState({ name: 'First', files: [] });
        const second = new WorkbenchState({ name: 'Second', files: [] });
        const calls: string[] = [];
        first.api.event.on('status', (id) => calls.push('first:' + id));
        second.api.event.on('status', (id) => calls.push('second:' + id));
        first.events.emit('status', 'open');
        first.disposeRegistrations();
        first.events.emit('status', 'late');
        second.events.emit('status', 'open');
        expect(calls).toEqual(['first:open', 'second:open']);
        second.disposeRegistrations();
    });

    it('retains explicit VS Code-style theme import', () => {
        const data = getThemeData({
            id: 'custom',
            label: 'Custom',
            type: 'light',
            colors: { 'editor.background': '#ffffff' },
            tokenColors: [{ scope: 'comment', settings: { foreground: '#123456' } }],
        });
        expect(data.base).toBe('vs');
        expect(data.colors['editor.background']).toBe('#ffffff');
        expect(data.rules).toContainEqual({ token: 'comment', foreground: '123456', fontStyle: undefined });
    });
});
