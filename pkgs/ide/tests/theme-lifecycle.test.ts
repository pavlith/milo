import { expect, it, vi } from 'vitest';
import { ThemeRegistry } from '@milo-platform/theme/registry';
import { MonacoThemePolicy } from '../src/lib/editor/theme-policy';
import { Themes } from '../src/lib/settings/themes.svelte';
import { Preferences } from '../src/lib/settings/preferences.svelte';

it('loads once on demand and prevents removed or replaced registrations from returning', async () => {
    const registry = new ThemeRegistry<{ id: string; label: string; color?: string }>();
    let finish!: (value: { color: string }) => void;
    const loader = vi.fn(() => new Promise<{ color: string }>((resolve) => (finish = resolve)));
    const remove = registry.register({ id: 'custom', label: 'Custom' }, loader);
    expect(loader).not.toHaveBeenCalled();
    const pending = registry.load('custom');
    expect(registry.load('custom')).toBe(pending);
    await Promise.resolve();
    remove();
    registry.register({ id: 'custom', label: 'Replacement' });
    remove(); // An old owner's cleanup must not remove the replacement.
    finish({ color: '#123456' });
    await expect(pending).rejects.toMatchObject({ name: 'AbortError' });
    expect(registry.get('custom')?.label).toBe('Replacement');
    expect(loader).toHaveBeenCalledTimes(1);
});
it('can retry a failed lazy load and disposes an updated owner contribution', async () => {
    const registry = new ThemeRegistry<{ id: string; label: string; color?: string }>();
    const loader = vi
        .fn()
        .mockRejectedValueOnce(Error('offline'))
        .mockResolvedValue({ color: '#abcdef' });
    const source = { id: 'custom', label: 'Custom' };
    const remove = registry.register(source, loader);
    await expect(registry.load('custom')).rejects.toThrow('offline');
    expect((await registry.load('custom')).color).toBe('#abcdef');
    expect(registry.isRegistered(source)).toBe(true);
    await registry.load('custom');
    expect(loader).toHaveBeenCalledTimes(2);
    registry.update({ id: 'custom', label: 'Updated' });
    remove();
    expect(registry.has('custom')).toBe(false);
});
it('keeps shell and editor selection separate and loads real built-in JSON on demand', async () => {
    const prefs = new Preferences();
    const themes = new Themes(prefs);
    prefs.theme = 'monokai';
    prefs.editorTheme = 'vs';
    expect(themes.getColorTheme().colors).toBeUndefined();
    expect(themes.getEditorTheme().uiTheme).toBe('vs');
    await themes.loadSelected();
    expect(themes.getColorTheme().colors?.['editor.background']).toMatch(/^#/);
    expect(themes.getColorTheme().rules?.length).toBeGreaterThan(0);
    expect(themes.getEditorTheme().uiTheme).toBe('vs');
    themes.dispose();
});
it('follows System changes and releases its media listener', () => {
    const prefs = new Preferences();
    const themes = new Themes(prefs);
    prefs.theme = 'system';
    const events = new EventTarget();
    const media = {
        matches: false,
        addEventListener: events.addEventListener.bind(events),
        removeEventListener: events.removeEventListener.bind(events),
    };
    const stop = themes.observeSystem(media);
    expect(themes.getColorTheme().uiTheme).toBe('vs');
    media.matches = true;
    events.dispatchEvent(new Event('change'));
    expect(themes.getEditorTheme().uiTheme).toBe('vs-dark');
    stop();
    media.matches = false;
    events.dispatchEvent(new Event('change'));
    expect(themes.getColorTheme().uiTheme).toBe('vs-dark');
});
it('lets the last focused IDE own Monaco without colliding theme IDs or inactive updates', () => {
    const apply = vi.fn();
    const policy = new MonacoThemePolicy(apply);
    const first = policy.register(),
        second = policy.register();
    const dark = { base: 'vs-dark' as const, colors: {}, rules: [], inherit: true };
    const light = { ...dark, base: 'vs' as const };
    first.update(dark);
    const firstName = apply.mock.lastCall![0];
    second.update(light);
    expect(apply).toHaveBeenCalledTimes(1);
    second.activate();
    second.activate();
    expect(apply.mock.lastCall![0]).not.toBe(firstName);
    first.update(light);
    expect(apply).toHaveBeenCalledTimes(2);
    second.dispose();
    expect(apply.mock.lastCall).toEqual([firstName, light]);
    first.dispose();
    const count = apply.mock.calls.length;
    first.activate();
    policy.refresh();
    expect(apply).toHaveBeenCalledTimes(count);
});
