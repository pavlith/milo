import type { Command } from '../extensions/contributions.svelte';
import type { WorkbenchState } from '../workbench/state.svelte';
import type { Group } from './group.svelte';
import type { Document } from '../workspace/documents';
export interface EditorTab {
    id: string | number;
    name?: string;
    data?: { path?: string; value?: string; language?: string };
}

export function createEditorServices(bench: WorkbenchState) {
    const listen = bench.events.listen;
    const aliases = new Map<string | number, WeakRef<Document>>();
    const resolve = (id: string | number) => {
        const file = aliases.get(id)?.deref();
        return file && bench.files.includes(file) ? file : bench.files.find((file) => file.path === id);
    };
    function groupFor(ref: Group | string = bench.current) {
        const group = typeof ref === 'string' ? bench.groups.find((group) => group.id === ref) : ref;
        if (!group || !bench.groups.includes(group)) throw Error('Unknown editor group');
        return group;
    }
    function open(input: string | Document | EditorTab, ref: Group | string = bench.current) {
        const group = groupFor(ref);
        if (typeof input === 'string') {
            const file = resolve(input);
            if (!file) throw Error('Unknown file: ' + input);
            bench.open(file, group);
            return file;
        }
        const path = 'id' in input ? (input.data?.path ?? input.name ?? String(input.id)) : input.path;
        let file = resolve('id' in input ? input.id : path) ?? resolve(path);
        if (!file) {
            const data = 'id' in input ? input.data : input;
            file = bench.addDocument({ path, value: data?.value ?? '', language: data?.language });
        }
        if ('id' in input) aliases.set(input.id, new WeakRef(file));
        bench.open(file, group);
        return file;
    }
    function updateGroup(
        ref: Group | string,
        patch: Partial<Pick<Group, 'active' | 'actions' | 'menus'>>
    ) {
        const group = groupFor(ref);
        if (patch.actions) group.actions = patch.actions;
        if (patch.menus) group.menus = patch.menus;
        if (patch.active) bench.open(patch.active, group);
    }
    async function closeWhere(group: Group, filter: (file: Document, index: number) => boolean) {
        for (const file of group.tabs.filter(filter))
            if (!(await bench.requestClose(file, group))) break;
    }
    return {
        resolve,
        editorTree: {
            onClose: listen('close'),
            onCloseOthers: listen('closeOther'),
            onCloseSaved: listen('closeSaved'),
            onToolbarClick: listen('editorAction'),
            onSelect: listen('select'),
            onCloseAll: listen('closeAll'),
            onLayout: listen('layout'),
            onSaveAll: listen('saveAll'),
        },
        editor: {
            open,
            get editorInstance() {
                return bench.editors?.instances.get(bench.current);
            },
            getTabById(id: string | number, ref?: Group | string) {
                const file = resolve(id);
                if (!file) return;
                const groups = ref === undefined ? bench.groups : [groupFor(ref)];
                return groups.some((group) => group.tabs.includes(file)) ? file : undefined;
            },
            setEntry: (component: WorkbenchState['editorEntry']) => (bench.editorEntry = component),
            setDefaultActions: (items: Command[]) => (bench.defaultActions = items),
            setDefaultMenus: (items: Command[]) => (bench.defaultMenus = items),
            getDefaultActions: () => bench.defaultActions,
            getDefaultMenus: () => bench.defaultMenus,
            updateActions: (items: Command[], ref?: Group | string) => (groupFor(ref).actions = items),
            updateGroup,
            updateCurrentGroup: (patch: Parameters<typeof updateGroup>[1]) =>
                updateGroup(bench.current, patch),
            onCloseAll: listen('closeAll'),
            onCloseOther: listen('closeOther'),
            onCloseToLeft: listen('closeLeft'),
            onCloseToRight: listen('closeRight'),
            onActionsClick: listen('editorAction'),
            updateTab(tab: EditorTab) {
                const file = resolve(tab.id);
                if (!file) throw Error('Unknown file: ' + tab.id);
                if (tab.data?.value !== undefined) file.value = tab.data.value;
                if (tab.data?.language !== undefined) file.language = tab.data.language;
                bench.events.emit('update', file);
                return file;
            },
            setActive(id: string | number, groupId: string) {
                const group = bench.groups.find((item) => item.id === groupId);
                const file = resolve(id);
                if (group && file) bench.open(file, group);
            },
            getGroupIdByTab(id: string | number) {
                const file = resolve(id);
                return file
                    ? (bench.groups.find((group) => group.tabs.includes(file))?.id ?? null)
                    : null;
            },
            moveTab: (file: Document, source: Group, destination: Group, index: number) =>
                bench.moveTab(file, source, destination, index),
            onUpdateTab: listen('update'),
            onMoveTab: listen('move'),
            updateEditorOptions: (options: import('monaco-editor').editor.IEditorOptions) =>
                (bench.editorOptions = { ...bench.editorOptions, ...options }),
            setGroupEditorValue(group: Group, value: string) {
                if (!group.active) return;
                group.active.value = value;
                bench.events.emit('update', group.active);
            },
            getState: () => ({ groups: bench.groups, current: bench.current }),
            getGroupById: (id: string) => bench.groups.find((group) => group.id === id),
            isOpened: (id: string | number) =>
                bench.groups.some((group) => group.tabs.some((file) => file === resolve(id))),
            closeTab(id: string | number, groupId = bench.current.id) {
                const group = bench.groups.find((group) => group.id === groupId);
                const file = resolve(id);
                if (group && file && group.tabs.includes(file)) bench.requestClose(file, group);
            },
            async closeAll(ref?: Group | string) {
                const group = groupFor(ref);
                await closeWhere(group, () => true);
                if (!group.tabs.length) bench.events.emit('closeAll', group);
            },
            async closeSaved(ref?: Group | string) {
                const group = groupFor(ref);
                await closeWhere(group, (file) => !bench.dirty(file));
                bench.events.emit('closeSaved', group);
            },
            closeOther(file: Document, ref?: Group | string) {
                const group = groupFor(ref);
                if (!group.tabs.includes(file)) return;
                bench.events.emit('closeOther', file, group);
                return closeWhere(group, (other) => other !== file);
            },
            closeToLeft(file: Document, ref?: Group | string) {
                const group = groupFor(ref);
                const index = group.tabs.indexOf(file);
                if (index < 0) return;
                bench.events.emit('closeLeft', file, group);
                return closeWhere(group, (_, i) => i < index);
            },
            closeToRight(file: Document, ref?: Group | string) {
                const group = groupFor(ref);
                const index = group.tabs.indexOf(file);
                if (index < 0) return;
                bench.events.emit('closeRight', file, group);
                return closeWhere(group, (_, i) => i > index);
            },
            cloneGroup: (ref?: Group | string) => bench.cloneGroup(groupFor(ref)),
            save: () => bench.save(),
            onOpenTab: listen('open'),
            onSelectTab: listen('select'),
            onCloseTab: listen('close'),
            onEditorInstanceMount: listen('mount'),
            onSave: listen('save'),
        },
    };
}
