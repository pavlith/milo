import { SvelteMap } from 'svelte/reactivity';
import { language, type Document, type Workspace, type WorkspaceChange } from './documents';

export interface FileChangeResult {
    created?: Document;
    removed: Document[];
    remap: (path: string) => string | undefined;
}

/** Owns document identity and saved text independently of editors and panels. */
export class WorkspaceFiles {
    files = $state<Document[]>([]);
    folders = $state<string[]>([]);
    changing = $state(false);
    private saved = new SvelteMap<string, string>();

    constructor(private workspace: Workspace) {
        this.folders = [...(workspace.folders ?? [])];
        this.files = workspace.files.map((file) => ({ language: language(file.path), ...file }));
        for (const file of this.files) {
            if (this.saved.has(file.path)) throw Error('Duplicate file ' + file.path);
            this.saved.set(file.path, file.value);
        }
    }

    directories = $derived.by(() => {
        const dirs = new Set(this.folders);
        for (const path of [...this.folders, ...this.files.map((file) => file.path)]) {
            const parts = path.split('/');
            for (let i = 1; i < parts.length; i++) dirs.add(parts.slice(0, i).join('/'));
        }
        return [...dirs].sort();
    });

    original(file: Document) {
        return this.saved.get(file.path) ?? '';
    }
    dirty(file: Document) {
        return this.saved.get(file.path) !== file.value;
    }
    async save(snapshot: Document) {
        if (!this.workspace.save) return false;
        await this.workspace.save(snapshot);
        this.saved.set(snapshot.path, snapshot.value);
        return true;
    }

    private validate(path: string) {
        if (
            !path ||
            path.split('/').some((part) => !part.trim() || part === '.' || part === '..') ||
            this.directories.includes(path) ||
            this.files.some((file) => file.path === path || path.startsWith(file.path + '/'))
        ) {
            throw Error('Invalid or occupied path: ' + path);
        }
    }
    private insert(file: Document) {
        this.files.push({ ...file, language: file.language ?? language(file.path) });
        this.saved.set(file.path, file.value);
        return this.files.at(-1)!;
    }
    add(file: Document) {
        if (this.changing) throw Error('A workspace operation is in progress');
        this.validate(file.path);
        return this.insert(file);
    }

    change(change: WorkspaceChange): FileChangeResult | Promise<FileChangeResult> | undefined {
        const { kind, path, folder, to, value } = change;
        const contains = (name: string) => name === path || (folder && name.startsWith(path + '/'));
        if (
            kind !== 'create' &&
            !(folder ? this.directories.includes(path) : this.files.some((file) => file.path === path))
        )
            return;
        if (kind === 'create') this.validate(path);
        if (kind === 'rename') {
            if (!to || contains(to)) throw Error('Invalid or occupied path');
            this.validate(to);
        }
        const apply = (): FileChangeResult => {
            if (kind === 'create') {
                if (folder) this.folders.push(path);
                const created = folder ? undefined : this.insert({ path, value: value ?? '' });
                return { created, removed: [], remap: (name) => name };
            }
            const remap = (name: string) =>
                !contains(name) ? name : kind === 'delete' ? undefined : to! + name.slice(path.length);
            const removed: Document[] = [];
            for (const file of this.files) {
                if (!contains(file.path)) continue;
                const next = remap(file.path);
                const original = this.original(file);
                this.saved.delete(file.path);
                if (next === undefined) {
                    removed.push(file);
                } else {
                    file.path = next;
                    file.language = language(next);
                    this.saved.set(next, original);
                }
            }
            if (removed.length) this.files = this.files.filter((file) => !contains(file.path));
            this.folders = this.folders.map(remap).filter((name): name is string => name !== undefined);
            return { removed, remap };
        };
        // Keep synchronous hosts atomic. Async hosts commit only after persistence succeeds.
        this.changing = true;
        try {
            const pending = this.workspace.change?.(change);
            if (pending)
                return pending.then(apply).finally(() => {
                    this.changing = false;
                });
            const result = apply();
            this.changing = false;
            return result;
        } catch (error) {
            this.changing = false;
            throw error;
        }
    }
}
