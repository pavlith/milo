export interface ThemeDescriptor {
    id: string;
    label: string;
}
export type ThemeLoader<T> = (signal: AbortSignal) => Promise<Partial<T>>;
type Entry<T> = {
    owner: symbol;
    source: T;
    controller: AbortController;
    loader?: ThemeLoader<T>;
    pending?: Promise<T>;
};

/** Host-neutral catalog. Loaders run only on demand; disposed registrations cannot return. */
export class ThemeRegistry<T extends ThemeDescriptor> {
    private readonly entries = new Map<string, Entry<T>>();
    private readonly themes: Map<string, T>;
    constructor(themes: Map<string, T> = new Map()) {
        this.themes = themes;
        if (themes.size) throw Error('Theme backing map must be empty');
    }
    get(id: string) {
        return this.themes.get(id);
    }
    has(id: string) {
        return this.themes.has(id);
    }
    isRegistered(theme: T) {
        return this.entries.get(theme.id)?.source === theme || this.get(theme.id) === theme;
    }
    values() {
        return this.themes.values();
    }
    register(theme: T, loader?: ThemeLoader<T>): () => void {
        if (!theme.id.trim()) throw Error('Theme ID is required');
        if (this.has(theme.id)) throw Error("Duplicate theme: " + theme.id);
        const id = theme.id;
        const owner = Symbol(id);
        this.entries.set(theme.id, { owner, source: theme, controller: new AbortController(), loader });
        this.themes.set(theme.id, theme);
        return () => {
            if (this.entries.get(id)?.owner === owner) this.remove(id);
        };
    }
    update(theme: T, loader?: ThemeLoader<T>) {
        const entry = this.entries.get(theme.id);
        if (!entry) throw Error("Unknown theme: " + theme.id);
        entry.controller.abort();
        this.entries.set(theme.id, {
            owner: entry.owner,
            source: entry.source,
            controller: new AbortController(),
            loader,
        });
        this.themes.set(theme.id, theme);
    }
    remove(id: string) {
        this.entries.get(id)?.controller.abort();
        this.entries.delete(id);
        this.themes.delete(id);
    }
    clear() {
        for (const id of this.entries.keys()) this.remove(id);
    }
    load(id: string): Promise<T> {
        const entry = this.entries.get(id);
        const theme = this.get(id);
        if (!entry || !theme) return Promise.reject(Error("Unknown theme: " + id));
        if (entry.pending) return entry.pending;
        if (!entry.loader) return Promise.resolve(theme);
        const loader = entry.loader;
        const request = Promise.resolve()
            .then(() => {
                entry.controller.signal.throwIfAborted();
                return loader(entry.controller.signal);
            })
            .then((data) => {
                if (entry.controller.signal.aborted || this.entries.get(id) !== entry)
                    throw new DOMException("Theme registration was removed or replaced", "AbortError");
                const loaded = { ...theme, ...data, id: theme.id, label: theme.label };
                this.themes.set(id, loaded);
                entry.loader = undefined;
                return loaded;
            })
            .finally(() => {
                if (entry.pending === request) entry.pending = undefined;
            });
        entry.pending = request;
        return request;
    }
}
