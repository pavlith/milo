import { language, type Document, type Workspace } from '../lib';

const storageKey = 'molecule:demo:workspace';
interface Snapshot {
    files: Document[];
    folders: string[];
}

export function browserWorkspace(storage: Storage): Workspace {
    const stored = storage.getItem(storageKey);
    let snapshot: Snapshot = stored ? JSON.parse(stored) : { files: [], folders: [] };

    function persist(next: Snapshot) {
        storage.setItem(storageKey, JSON.stringify(next));
        snapshot = next;
    }

    const settingsKey = storageKey + ':settings';
    const themesKey = storageKey + ':themes';
    const layoutKey = storageKey + ':layout';
    const storedLayout = storage.getItem(layoutKey);
    const storedThemes = storage.getItem(themesKey);
    return {
        beforeLoad(api) {
            api.settings.onChangeSettings((settings) =>
                storage.setItem(settingsKey, JSON.stringify(settings))
            );
            api.panel.appendOutput('Workspace ready');
        },
        layoutStorage: {
            initial: storedLayout === null ? undefined : JSON.parse(storedLayout),
            save: (snapshot) => storage.setItem(layoutKey, JSON.stringify(snapshot)),
        },
        themeStorage: {
            initial: storedThemes === null ? undefined : JSON.parse(storedThemes),
            save: (snapshot) => storage.setItem(themesKey, JSON.stringify(snapshot)),
        },
        settings: JSON.parse(storage.getItem(settingsKey) ?? '{}'),
        name: 'Milo IDE',
        ...snapshot,
        save(file) {
            persist({
                ...snapshot,
                files: snapshot.files.some((old) => old.path === file.path)
                    ? snapshot.files.map((old) => (old.path === file.path ? file : old))
                    : [...snapshot.files, file],
            });
        },
        change({ kind, path, folder, to, value }) {
            const next = structuredClone(snapshot);
            const inside = (name: string) => name === path || (folder && name.startsWith(path + '/'));
            if (kind === 'create') {
                if (folder) next.folders.push(path);
                else next.files.push({ path, value: value ?? '' });
            } else if (kind === 'delete') {
                next.folders = next.folders.filter((name) => !inside(name));
                next.files = next.files.filter((file) => !inside(file.path));
            } else if (to) {
                const move = (name: string) => (inside(name) ? to + name.slice(path.length) : name);
                next.folders = next.folders.map(move);
                for (const file of next.files)
                    if (inside(file.path)) {
                        file.path = move(file.path);
                        file.language = language(file.path);
                    }
            }
            persist(next);
        },
    };
}
