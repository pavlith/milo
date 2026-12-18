import { expect, it, vi } from 'vitest';
import { WorkbenchState } from '../src/lib/workbench/state.svelte';
import { parseUserThemeFile, type UserThemeSnapshot } from '../src/lib/settings/user-themes.svelte';
const json = JSON.stringify({
    name: 'Ocean',
    type: 'dark',
    colors: { 'editor.background': '#123456' },
    tokenColors: [{ scope: 'comment', settings: { foreground: '#abcdef', fontStyle: 'italic' } }],
});

it('persists imported themes, restores them and resets selected themes only after deletion is saved', async () => {
    let saved: UserThemeSnapshot | undefined;
    const bench = new WorkbenchState({
        name: 'Test',
        files: [],
        themeStorage: {
            save: (value) => {
                saved = value;
            },
        },
    });
    const source = await bench.userThemes.import(json);
    expect(source.id).toBe('user:Ocean');
    bench.prefs.theme = source.id;
    bench.prefs.editorTheme = source.id;
    bench.themes.reset();
    expect(bench.themes.getThemeById(source.id)?.colors?.['editor.background']).toBe('#123456');
    const restored = new WorkbenchState({
        name: 'Restored',
        files: [],
        themeStorage: { initial: saved },
        settings: { theme: source.id },
    });
    expect(restored.themes.getColorTheme().id).toBe(source.id);
    await expect(bench.userThemes.import(json)).rejects.toMatchObject({ code: 'duplicate' });
    bench.prefs.theme = source.id;
    bench.prefs.editorTheme = source.id;
    await bench.userThemes.remove(source.id);
    expect(saved?.themes).toEqual([]);
    expect(bench.prefs.theme).toBe('vs-dark');
    expect(bench.prefs.editorTheme).toBe('');
    restored.disposeRegistrations();
    bench.disposeRegistrations();
});
it('leaves the catalog and preferences unchanged when persistence fails', async () => {
    const save = vi.fn().mockRejectedValue(Error('quota exceeded'));
    const bench = new WorkbenchState({ name: 'Test', files: [], themeStorage: { save } });
    await expect(bench.userThemes.import(json)).rejects.toMatchObject({ code: 'storage' });
    expect(bench.userThemes.items).toEqual([]);
    expect(bench.themes.getThemeById('user:Ocean')).toBeUndefined();
    save.mockResolvedValue(undefined);
    const source = await bench.userThemes.import(json);
    bench.prefs.theme = source.id;
    save.mockRejectedValue(Error('offline'));
    await expect(bench.userThemes.remove(source.id)).rejects.toMatchObject({ code: 'storage' });
    expect(bench.themes.getColorTheme().id).toBe(source.id);
    expect(bench.userThemes.items).toHaveLength(1);
    bench.disposeRegistrations();
});
it('does not publish a late save into a disposed runtime and rejects overlapping writes', async () => {
    let finish!: () => void;
    const bench = new WorkbenchState({
        name: 'Test',
        files: [],
        themeStorage: { save: () => new Promise<void>((resolve) => (finish = resolve)) },
    });
    const pending = bench.userThemes.import(json);
    await expect(bench.userThemes.import(json)).rejects.toMatchObject({ code: 'busy' });
    bench.disposeRegistrations();
    finish();
    await expect(pending).rejects.toMatchObject({ code: 'disposed' });
    expect(bench.userThemes.items).toEqual([]);
    expect(bench.themes.getThemeById('user:Ocean')).toBeUndefined();
});
it('rejects incompatible storage and unsafe imports before any write', () => {
    const save = vi.fn();
    expect(
        () =>
            new WorkbenchState({
                name: 'Test',
                files: [],
                themeStorage: { initial: { version: 2, themes: [] }, save },
            })
    ).toThrow();
    expect(save).not.toHaveBeenCalled();
    for (const value of [
        '{',
        JSON.stringify({ name: 'Bad', include: 'https://example.com/theme.json' }),
        JSON.stringify({ name: 'Bad', colors: { 'editor.background': 'red;position:fixed' } }),
    ]) {
        expect(() => parseUserThemeFile(value)).toThrow();
    }
});
