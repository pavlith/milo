import type { ColorTheme, Themes } from './themes.svelte';
import { getThemeData, type ThemeSource } from './theme-data';
import type { Preferences } from './preferences.svelte';

export interface UserThemeSnapshot {
    version: 1;
    themes: ThemeSource[];
}
export interface ThemeStorage {
    /** Versioned snapshot supplied by the host. Invalid data fails before any write. */
    initial?: unknown;
    save?: (snapshot: UserThemeSnapshot, signal: AbortSignal) => void | Promise<void>;
}
export class UserThemeError extends Error {
    constructor(
        readonly code: 'invalid' | 'duplicate' | 'storage' | 'busy' | 'disposed',
        options?: ErrorOptions
    ) {
        super(code, options);
    }
}
const invalid = () => {
    throw new UserThemeError('invalid');
};
function record(value: unknown): Record<string, unknown> {
    if (!value || typeof value !== 'object' || Array.isArray(value)) return invalid();
    return value as Record<string, unknown>;
}
function text(value: unknown, limit = 200): string {
    if (
        typeof value !== 'string' ||
        !value.trim() ||
        value.length > limit ||
        /[\u0000-\u001f]/.test(value)
    )
        return invalid();
    return value.trim();
}
const hex = /^#(?:[\da-f]{3}|[\da-f]{4}|[\da-f]{6}|[\da-f]{8})$/i;
/** Imports data only. Includes, URLs, CSS expressions and executable loaders are unsupported. */
export function parseUserTheme(value: unknown, fallbackName?: string): ThemeSource {
    const input = record(value);
    if (input.include !== undefined || input.load !== undefined) return invalid();
    const label = text(input.label ?? input.name ?? fallbackName ?? input.id, 160);
    const rawId = text(input.id ?? label);
    const id = rawId.startsWith('user:') ? rawId : 'user:' + rawId;
    if (id.length <= 5 || id.length > 200) return invalid();
    const base =
        input.uiTheme ?? (input.type === 'light' ? 'vs' : input.type === 'hc' ? 'hc-black' : 'vs-dark');
    if (
        !['vs', 'vs-dark', 'hc-black', 'hc-light'].includes(String(base)) ||
        (input.type !== undefined && !['light', 'dark', 'hc'].includes(String(input.type)))
    )
        return invalid();
    const colors: Record<string, string> = {};
    const entries = Object.entries(record(input.colors ?? {}));
    if (entries.length > 1024) return invalid();
    for (const [key, color] of entries) {
        if (
            key.length > 128 ||
            !/^[a-z][\w.-]*$/i.test(key) ||
            typeof color !== 'string' ||
            !hex.test(color)
        )
            return invalid();
        colors[key] = color;
    }
    if (input.tokenColors !== undefined && !Array.isArray(input.tokenColors)) return invalid();
    const tokens = (input.tokenColors ?? []) as unknown[];
    if (tokens.length > 10000) return invalid();
    const tokenColors: NonNullable<ThemeSource['tokenColors']> = [];
    for (const raw of tokens) {
        const token = record(raw);
        const settings = record(token.settings);
        // Unscoped VS Code defaults are represented by editor colors/Monaco's base.
        if (token.scope === undefined) continue;
        const scopes = Array.isArray(token.scope) ? token.scope : [token.scope];
        if (!scopes.length || scopes.length > 128) return invalid();
        const scope = scopes.flatMap((item) =>
            text(item, 2048)
                .split(',')
                .map((part) => text(part, 2048))
        );
        if (scope.length > 128) return invalid();
        if (
            settings.foreground !== undefined &&
            (typeof settings.foreground !== 'string' || !hex.test(settings.foreground))
        )
            return invalid();
        if (
            settings.fontStyle !== undefined &&
            (typeof settings.fontStyle !== 'string' ||
                !/^(?:(?:italic|bold|underline|strikethrough)(?:\s+|$))*$/.test(settings.fontStyle))
        )
            return invalid();
        tokenColors.push({
            scope,
            settings: {
                foreground: settings.foreground as string | undefined,
                fontStyle: settings.fontStyle as string | undefined,
            },
        });
    }
    if (!entries.length && !tokenColors.length) return invalid();
    return { id, label, uiTheme: String(base), colors, tokenColors };
}
export function parseUserThemeFile(json: string, name?: string): ThemeSource {
    if (json.length > 2 * 1024 * 1024) return invalid();
    try {
        return parseUserTheme(JSON.parse(json), name);
    } catch (error) {
        if (error instanceof UserThemeError) throw error;
        return invalid();
    }
}
function snapshot(value: unknown): ThemeSource[] {
    if (value === undefined) return [];
    const input = record(value);
    if (
        input.version !== 1 ||
        !Array.isArray(input.themes) ||
        input.themes.length > 64 ||
        JSON.stringify(input).length > 8 * 1024 * 1024
    )
        return invalid();
    const entries = input.themes;
    const sources = entries.map((item) => parseUserTheme(item));
    if (sources.some((source, index) => source.id !== record(entries[index]).id)) return invalid();
    if (new Set(sources.map((item) => item.id)).size !== sources.length) return invalid();
    return sources;
}

/** Persist first, then publish. Failed writes leave the catalog and preferences unchanged. */
export class UserThemes {
    private sources = $state.raw<ThemeSource[]>([]);
    private readonly releases = new Map<string, () => void>();
    private disposed = false;
    busy = $state(false);
    get items(): readonly ThemeSource[] {
        return this.sources;
    }
    get persistent() {
        return !!this.storage?.save;
    }
    constructor(
        private themes: Themes,
        private prefs: Preferences,
        private signal: AbortSignal,
        private storage?: ThemeStorage
    ) {
        const initial = snapshot(storage?.initial);
        for (const source of initial) {
            if (themes.getThemeById(source.id)) throw new UserThemeError('duplicate');
        }
        for (const source of initial) this.install(source);
        this.sources = initial;
    }
    private install(source: ThemeSource) {
        const normalized = getThemeData(source);
        const theme: ColorTheme = {
            id: source.id,
            label: source.label,
            uiTheme: normalized.base,
            colors: normalized.colors,
            rules: normalized.rules,
        };
        this.releases.set(source.id, this.themes.registerUserTheme(theme));
    }
    private async persist(next: ThemeSource[]) {
        if (this.disposed || this.signal.aborted) throw new UserThemeError('disposed');
        if (this.busy) throw new UserThemeError('busy');
        this.busy = true;
        try {
            await this.storage?.save?.(structuredClone({ version: 1, themes: next }), this.signal);
            if (this.disposed || this.signal.aborted) throw new UserThemeError('disposed');
        } catch (error) {
            if (error instanceof UserThemeError) throw error;
            throw new UserThemeError('storage', { cause: error });
        } finally {
            this.busy = false;
        }
    }
    async import(json: string, name?: string): Promise<ThemeSource> {
        if (this.disposed || this.signal.aborted) throw new UserThemeError('disposed');
        const source = parseUserThemeFile(json, name);
        if (this.sources.length >= 64) throw new UserThemeError('invalid');
        if (this.themes.getThemeById(source.id)) throw new UserThemeError('duplicate');
        const next = [...this.sources, source];
        if (JSON.stringify(next).length > 8 * 1024 * 1024) throw new UserThemeError('invalid');
        await this.persist(next);
        this.install(source);
        this.sources = next;
        return source;
    }
    async remove(id: string) {
        if (!this.releases.has(id)) return;
        const next = this.sources.filter((source) => source.id !== id);
        await this.persist(next);
        this.releases.get(id)?.();
        this.releases.delete(id);
        this.sources = next;
        if (this.prefs.theme === id) this.prefs.theme = 'vs-dark';
        if (this.prefs.editorTheme === id) this.prefs.editorTheme = '';
    }
    dispose() {
        this.disposed = true;
        for (const release of this.releases.values()) release();
        this.releases.clear();
    }
}
