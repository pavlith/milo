import { SvelteMap } from 'svelte/reactivity';
import minimal from '../../../assets/fileicons/vs_minimal-icon-theme.json';
const assets = import.meta.glob<string>('../../../assets/fileicons/images/*.svg', {
    eager: true,
    query: '?url',
    import: 'default',
});
export type FileKind = 'file' | 'folder' | 'folderExpanded' | 'rootFolder' | 'rootFolderExpanded';
type Icons = Partial<Record<FileKind, string>> & {
    fileExtensions?: Record<string, string>;
    fileNames?: Record<string, string>;
    languageIds?: Record<string, string>;
};
export interface IconTheme extends Icons {
    id: string;
    label?: string;
    iconDefinitions: Record<string, { iconPath: string }>;
    light?: Icons;
    highContrast?: Icons;
}
export const minimalTheme: IconTheme = {
    ...minimal,
    id: 'vs-minimal',
    label: 'Minimal',
    iconDefinitions: Object.fromEntries(
        Object.entries(minimal.iconDefinitions).map(([id, entry]) => [
            id,
            { iconPath: assets['../../../assets/fileicons/' + entry.iconPath.slice(2)] },
        ])
    ),
};
export class IconThemes {
    registry = new SvelteMap<string, IconTheme>([[minimalTheme.id, minimalTheme]]);
    constructor(
        private prefs: Pick<import('../settings/preferences.svelte').Preferences, 'iconTheme'>
    ) {}
    get current() {
        return this.prefs.iconTheme;
    }
    setTheme(id: string) {
        if (!this.registry.has(id)) return false;
        this.prefs.iconTheme = id;
        return true;
    }
    resolve(kind: FileKind, path: string, base: string, language?: string) {
        const theme = this.registry.get(this.current) ?? minimalTheme;
        const palette =
            base === 'vs' ? theme.light : base.startsWith('hc-') ? theme.highContrast : undefined;
        const name = path.split('/').at(-1) ?? '';
        const ext = name.split('.').slice(1);
        let id: string | undefined;
        if (kind === 'file') {
            id = palette?.fileNames?.[name] ?? theme.fileNames?.[name];
            while (!id && ext.length) {
                const key = ext.join('.').toLowerCase();
                id = palette?.fileExtensions?.[key] ?? theme.fileExtensions?.[key];
                ext.shift();
            }
            if (!id && language) id = palette?.languageIds?.[language] ?? theme.languageIds?.[language];
        }
        const key = id ?? palette?.[kind] ?? theme[kind];
        return key ? theme.iconDefinitions[key]?.iconPath : undefined;
    }
}
