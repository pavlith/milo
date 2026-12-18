import type { Extension } from '../extensions/contributions.svelte';
import type { WorkbenchAPI } from '../core/api';
export interface Document {
    path: string;
    value: string;
    language?: string;
}
export interface Workspace {
    name: string;
    files: Document[];
    folders?: string[];
    save?: (file: Document) => Promise<void> | void;
    extensions?: Extension[];
    defaultLocale?: string;
    preferences?: import('../../runtime/model/platform').PreferenceStorage;
    layoutStorage?: import('../layout/persistence').LayoutStorage;
    themeStorage?: import('../settings/user-themes.svelte').ThemeStorage;
    settings?: Partial<import('../settings/preferences.svelte').Settings>;

    beforeLoad?: (api: WorkbenchAPI) => void;

    // Host controls persistence for structural changes.
    change?: (change: WorkspaceChange) => void | Promise<void>;
}
export interface WorkspaceChange {
    kind: 'create' | 'delete' | 'rename';
    path: string;
    folder: boolean;
    to?: string;
    value?: string;
}

export function language(path: string) {
    const languages: Record<string, string> = {
        ts: 'typescript',
        js: 'javascript',
        html: 'html',
        svelte: 'html',
        md: 'markdown',
        css: 'css',
        json: 'json',
    };
    return languages[path.split('.').at(-1) ?? ''] ?? 'plaintext';
}
