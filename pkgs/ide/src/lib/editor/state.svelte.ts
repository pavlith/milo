import type { Events } from '../core/events';
import type { Document } from '../workspace/documents';
import { Group } from './group.svelte';
import { createWorkbenchRuntime, type WorkbenchRuntime } from '../../runtime/shared/runtime';
import type { EditorWorkspace } from '../../runtime/editors/model';

export interface EditorTarget {
    group: Group;
    line: number;
    column: number;
}

/** File/resource adapter. All topology, selection and tab lifecycle belong to the runtime. */
export class EditorState {
    readonly runtime: WorkbenchRuntime;
    private workspace = $state.raw<EditorWorkspace>();
    private readonly views = new Map<string, Group>();
    private readonly resources = new Map<string, Document>();
    private readonly references = new WeakMap<Document, string>();
    editorType?: (file: Document) => string;
    editorView?: (type: string) => import('../extensions/contributions.svelte').EditorView | undefined;
    resolveDocument?: (resource: string) => Document | undefined;
    resourceOf?: (file: Document) => string;
    getEditors?: () => import('./monaco.svelte').Editors | undefined;
    target = $state.raw<EditorTarget>();
    constructor(
        private readonly events: Events,
        private readonly reveal = () => {},
        runtime?: WorkbenchRuntime
    ) {
        this.runtime =
            runtime ??
            createWorkbenchRuntime({
                context: () => ({ layer: 'workbench', flags: ['workbench'] }),
                report: () => {},
            });
        this.runtime.lifetime.add(
            this.runtime.registry.register({
                id: 'ide.text',
                ownerId: 'ide',
                kind: 'resource',
                title: 'Text',
                describe: (resource) => {
                    const file = this.document(resource);
                    return file ? { title: file.path } : undefined;
                },
                canRestore: (resource) => !!this.document(resource),
                createSession: () => ({ state: this, dispose() {} }),
                load: () => import('./ResourceEditor.svelte'),
            })
        );
        this.workspace = this.runtime.manager.state;
        this.runtime.lifetime.add(
            this.runtime.manager.subscribe((workspace) => {
                this.workspace = workspace;
                for (const id of this.views.keys())
                    if (!workspace.groups.some((group) => group.id === id)) this.views.delete(id);
                if (this.target && !workspace.groups.some((group) => group.id === this.target!.group.id))
                    this.target = undefined;
            })
        );
        this.runtime.lifetime.add(() => {
            this.resources.clear();
            this.views.clear();
        });
    }
    resource(file: Document) {
        const ref = this.resourceOf?.(file) ?? file.path;
        const previous = this.references.get(file);
        this.resources.set(ref, file);
        this.references.set(file, ref);
        if (previous && previous !== ref) {
            for (const entry of this.runtime.registry.list())
                this.runtime.manager.renameResource(entry.id, previous, ref);
            this.resources.delete(previous);
        }
        return ref;
    }
    document = (resource: string) => this.resources.get(resource) ?? this.resolveDocument?.(resource);
    get state() {
        return this.workspace!;
    }
    get groups() {
        return this.workspace!.groups.map((group) => {
            let view = this.views.get(group.id);
            if (!view) {
                view = new Group(
                    group.id,
                    () => this.workspace!.groups.find((item) => item.id === group.id),
                    this.document
                );
                this.views.set(group.id, view);
            }
            return view;
        });
    }
    get current() {
        return this.groups.find((group) => group.id === this.workspace!.focusedGroupId)!;
    }
    tab(file: Document, group = this.current) {
        const snapshot = this.workspace!.groups.find((item) => item.id === group.id);
        const resource = this.references.get(file) ?? this.resourceOf?.(file) ?? file.path;
        return (
            snapshot?.tabs.find((tab) => tab.id === snapshot.activeId && tab.resource === resource) ??
            snapshot?.tabs.find((tab) => tab.resource === resource)
        );
    }
    focus(group: Group) {
        if (!this.groups.includes(group)) return false;
        this.runtime.manager.focusGroup(group.id);
        return true;
    }
    open(file: Document, group = this.current) {
        if (!this.focus(group)) return false;
        const isNew = !this.tab(file, group);
        this.reveal();
        this.runtime.manager.open(
            { editorTypeId: this.editorType?.(file) ?? 'ide.text', resource: this.resource(file) },
            { groupId: group.id }
        );
        if (isNew) this.events.emit('open', file, group);
        this.events.emit('select', file, group);
        return true;
    }
    jump(file: Document, line: number, column = 1) {
        if (this.open(file)) this.target = { group: this.current, line, column };
    }
    clone(source = this.current) {
        this.focus(source);
        this.runtime.manager.split('horizontal');
        const group = this.current;
        for (const file of source.tabs) this.open(file, group);
        group.actions = source.actions;
        group.menus = source.menus;
        if (source.active) this.open(source.active, group);
        return group;
    }
    split(file = this.current.active) {
        if (!file) return;
        this.runtime.manager.split('horizontal');
        this.open(file, this.current);
    }
    move(file: Document, source: Group | undefined, dest: Group, index: number) {
        if (
            !this.groups.includes(dest) ||
            (source && (!this.groups.includes(source) || !this.tab(file, source)))
        )
            return false;
        const duplicate = this.tab(file, dest);
        const tab = source && this.tab(file, source);
        const before = dest.tabs.filter((item) => item !== file)[Math.max(0, Math.trunc(index))];
        if (tab && (!duplicate || duplicate.id === tab.id))
            this.runtime.manager.moveTab(
                tab.id,
                dest.id,
                before ? this.tab(before, dest)?.id : undefined
            );
        else {
            this.open(file, dest);
            if (source && source !== dest) this.detach(file, source);
            const opened = this.tab(file, dest);
            if (opened)
                this.runtime.manager.moveTab(
                    opened.id,
                    dest.id,
                    before ? this.tab(before, dest)?.id : undefined
                );
        }
        this.events.emit('move', file, source ?? dest, dest, index);
        return true;
    }
    detach(file: Document, group = this.current) {
        const tab = this.groups.includes(group) && this.tab(file, group);
        if (!tab) return false;
        // The facade has already protected shared dirty documents before detaching.
        this.runtime.manager.setResourceDirty(tab, false);
        if (!this.runtime.manager.closeClean(tab.id)) return false;
        this.events.emit('close', file, group);
        return true;
    }
}
