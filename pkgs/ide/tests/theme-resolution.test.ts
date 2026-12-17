import { expect, it } from 'vitest';
import { resolveThemeColors, themeColorsStyle } from '@milo-platform/theme/resolver';
import { Themes } from '../src/lib/settings/themes.svelte';
import { Preferences } from '../src/lib/settings/preferences.svelte';

it('resolves full semantic palettes for light, dark and high contrast', () => {
    for (const mode of ['light', 'dark', 'high-contrast'] as const) {
        const tokens = resolveThemeColors({ mode });
        expect(tokens['popover-foreground']).toBe(tokens.foreground);
        expect(tokens['workbench-focus']).toBe(tokens.ring);
        expect(Object.keys(tokens).length).toBeGreaterThan(40);
    }
    expect(resolveThemeColors({ mode: 'high-contrast' }).border).toBe('#ffffff');
});
it('maps imported colors and rejects CSS injection and malformed hex values', () => {
    const tokens = resolveThemeColors({ mode: 'dark', colors: {
        'editor.background': '#123456', 'editor.foreground': '#12345',
        'panel.border': 'red;position:fixed',
    } });
    expect(tokens['workbench-editor']).toBe('#123456');
    expect(tokens.foreground).toBe('#dedfe4');
    expect(tokens.border).toBe('#32343a');
    expect(themeColorsStyle({ mode: 'light' })).toContain('--background:');
});
it('switches and resets themes independently between runtime instances', () => {
    const first = new Themes(new Preferences());
    const second = new Themes(new Preferences());
    expect(first.setTheme('vs')).toBe(true);
    expect(first.variables).not.toBe(second.variables);
    expect(second.getColorTheme().id).toBe('vs-dark');
    expect(first.setTheme('missing')).toBe(false);
    first.reset();
    expect(first.variables).toBe(second.variables);
});
